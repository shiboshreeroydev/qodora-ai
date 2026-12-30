// Qodora AI — Offline Model Studio. Run all of Shiboshree Roy's models offline.
//
// One Windows .exe. It serves a local UI on 127.0.0.1 only (nothing leaves
// this PC), scans models\ for .gguf files, talks to local Ollama if present,
// and can start the bundled llama.cpp engine (engines\llama-server.exe) to
// run a GGUF directly with no Ollama and no internet.
package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui/index.html
var uiHTML []byte

//go:embed ui/logo.png
var logoPNG []byte

const version = "1.0.0"

type Settings struct {
	Folders   []string `json:"folders"`
	OllamaURL string   `json:"ollama_url"`
}

type App struct {
	mu        sync.Mutex
	settings  Settings
	baseDir   string // folder of the .exe (or cwd in dev)
	dataDir   string
	ollamaURL string
	llamaURL  string // managed llama-server
	llamaCmd  *exec.Cmd
	llamaGGUF string
	llamaLog  *os.File
	client    *http.Client
}

type GGUFFile struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	SizeBytes int64  `json:"size_bytes"`
	SizeHuman string `json:"size_human"`
	CatalogID string `json:"catalog_id,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func humanSize(n int64) string {
	const u = 1024
	if n < u {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(u), 0
	for v := n / u; v >= u; v /= u {
		div *= u
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func exeDir() string {
	if p, err := os.Executable(); err == nil {
		d := filepath.Dir(p)
		// `go run` builds into a temp dir; fall back to cwd there.
		if !strings.Contains(d, "go-build") && !strings.Contains(d, os.TempDir()) {
			return d
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func (a *App) settingsPath() string { return filepath.Join(a.dataDir, "settings.json") }

func (a *App) loadSettings() {
	a.settings = Settings{OllamaURL: a.ollamaURL}
	if b, err := os.ReadFile(a.settingsPath()); err == nil {
		_ = json.Unmarshal(b, &a.settings)
	}
	if a.settings.OllamaURL != "" {
		a.ollamaURL = strings.TrimRight(a.settings.OllamaURL, "/")
	}
}

func (a *App) saveSettings() {
	a.settings.OllamaURL = a.ollamaURL
	b, _ := json.MarshalIndent(a.settings, "", "  ")
	_ = os.WriteFile(a.settingsPath(), b, 0644)
}

// scanFolders returns every folder searched for .gguf files.
func (a *App) scanFolders() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			out = append(out, p)
		}
	}
	add(filepath.Join(a.baseDir, "models"))
	if wd, err := os.Getwd(); err == nil {
		add(filepath.Join(wd, "models"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		add(filepath.Join(home, "QodoraModels"))
		add(filepath.Join(home, "Documents", "QodoraModels"))
	}
	for _, f := range a.settings.Folders {
		add(f)
	}
	return out
}

func (a *App) scanGGUF() []GGUFFile {
	var files []GGUFFile
	seen := map[string]bool{}
	for _, root := range a.scanFolders() {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, path)
				if rel != "." && strings.Count(rel, string(os.PathSeparator)) >= 2 {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(d.Name()), ".gguf") {
				return nil
			}
			abs, _ := filepath.Abs(path)
			if seen[strings.ToLower(abs)] {
				return nil
			}
			seen[strings.ToLower(abs)] = true
			info, err := d.Info()
			if err != nil {
				return nil
			}
			g := GGUFFile{Path: abs, Name: d.Name(), SizeBytes: info.Size(), SizeHuman: humanSize(info.Size())}
			if c := matchCatalog(d.Name()); c != nil {
				g.CatalogID = c.ID
			}
			files = append(files, g)
			return nil
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	if files == nil {
		files = []GGUFFile{}
	}
	return files
}

// --- Ollama / llama.cpp clients -------------------------------------------

type ollamaModel struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func (a *App) ollamaModels() ([]ollamaModel, bool) {
	req, _ := http.NewRequest("GET", a.ollamaURL+"/api/tags", nil)
	c := &http.Client{Timeout: 1200 * time.Millisecond}
	resp, err := c.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, false
	}
	var body struct {
		Models []ollamaModel `json:"models"`
	}
	if json.NewDecoder(resp.Body).Decode(&body) != nil {
		return nil, false
	}
	if body.Models == nil {
		body.Models = []ollamaModel{}
	}
	return body.Models, true
}

func (a *App) llamaHealthy() bool {
	c := &http.Client{Timeout: 900 * time.Millisecond}
	resp, err := c.Get(a.llamaURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func (a *App) engineBinary() string {
	name := "llama-server"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	candidates := []string{
		filepath.Join(a.baseDir, "engines", name),
		filepath.Join(a.baseDir, name),
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "engines", name))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

func (a *App) stopLlamaLocked() {
	if a.llamaCmd != nil && a.llamaCmd.Process != nil {
		_ = a.llamaCmd.Process.Kill()
		_, _ = a.llamaCmd.Process.Wait()
	}
	a.llamaCmd = nil
	a.llamaGGUF = ""
	if a.llamaLog != nil {
		a.llamaLog.Close()
		a.llamaLog = nil
	}
}

// startLlama launches the bundled llama.cpp server for one GGUF and waits
// until it answers /health (large models can take a minute on CPU).
func (a *App) startLlama(gguf string, ctx, threads int) error {
	if !strings.HasSuffix(strings.ToLower(gguf), ".gguf") {
		return fmt.Errorf("not a .gguf file: %s", gguf)
	}
	if _, err := os.Stat(gguf); err != nil {
		return fmt.Errorf("GGUF file not found: %s", gguf)
	}
	bin := a.engineBinary()
	if bin == "" {
		return fmt.Errorf("llama.cpp engine not found. Keep engines\\llama-server.exe next to this app, or install Ollama and use Register to Ollama")
	}
	a.mu.Lock()
	if a.llamaCmd != nil && a.llamaGGUF == gguf && a.llamaHealthy() {
		a.mu.Unlock()
		return nil
	}
	a.stopLlamaLocked()
	if ctx <= 0 {
		ctx = 4096
	}
	if threads <= 0 {
		threads = runtime.NumCPU()
		if threads > 8 {
			threads = 8
		}
	}
	port := strings.TrimPrefix(a.llamaURL, "http://127.0.0.1:")
	logFile, _ := os.Create(filepath.Join(a.dataDir, "llama-server.log"))
	cmd := exec.Command(bin,
		"-m", gguf,
		"--host", "127.0.0.1",
		"--port", port,
		"-c", strconv.Itoa(ctx),
		"-t", strconv.Itoa(threads),
		"--no-webui",
	)
	cmd.Dir = filepath.Dir(bin)
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		a.mu.Unlock()
		return fmt.Errorf("could not start engine: %w", err)
	}
	a.llamaCmd = cmd
	a.llamaGGUF = gguf
	a.llamaLog = logFile
	a.mu.Unlock()

	deadline := time.Now().Add(180 * time.Second)
	for time.Now().Before(deadline) {
		if a.llamaHealthy() {
			return nil
		}
		a.mu.Lock()
		dead := a.llamaCmd == nil || (a.llamaCmd.ProcessState != nil && a.llamaCmd.ProcessState.Exited())
		a.mu.Unlock()
		if dead {
			return fmt.Errorf("engine exited while loading the model. See data\\llama-server.log (common cause: not enough RAM for this GGUF)")
		}
		// Detect early exit without blocking.
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			a.mu.Lock()
			if a.llamaCmd == cmd {
				a.llamaCmd = nil
				a.llamaGGUF = ""
			}
			a.mu.Unlock()
			return fmt.Errorf("engine exited while loading the model (%v). See data\\llama-server.log (common cause: not enough RAM for this GGUF)", err)
		case <-time.After(700 * time.Millisecond):
		}
	}
	return fmt.Errorf("engine did not become ready in 180s. See data\\llama-server.log")
}

type chatStats struct {
	Engine       string  `json:"engine"`
	Model        string  `json:"model"`
	EvalCount    int     `json:"eval_count,omitempty"`
	TokensPerSec float64 `json:"tokens_per_sec,omitempty"`
	Seconds      float64 `json:"seconds"`
}

// collectOllama streams an Ollama chat, calling onToken per piece.
func collectOllama(client *http.Client, baseURL, model string, msgs []Message, temp float64, ctx int, onToken func(string)) (string, chatStats, error) {
	start := time.Now()
	payload := map[string]any{
		"model": model, "messages": msgs, "stream": true,
		"options": map[string]any{"temperature": temp, "num_ctx": ctx},
	}
	b, _ := json.Marshal(payload)
	resp, err := client.Post(baseURL+"/api/chat", "application/json", bytes.NewReader(b))
	if err != nil {
		return "", chatStats{}, fmt.Errorf("Ollama not reachable at %s — start Ollama first, or use the bundled engine with a GGUF file", baseURL)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return "", chatStats{}, fmt.Errorf("Ollama error %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var full strings.Builder
	stats := chatStats{Engine: "ollama", Model: model}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var chunk struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Done         bool   `json:"done"`
			EvalCount    int    `json:"eval_count"`
			EvalDuration int64  `json:"eval_duration"`
			Error        string `json:"error"`
		}
		if json.Unmarshal([]byte(line), &chunk) != nil {
			continue
		}
		if chunk.Error != "" {
			return full.String(), stats, fmt.Errorf("Ollama: %s", chunk.Error)
		}
		if chunk.Message.Content != "" {
			full.WriteString(chunk.Message.Content)
			if onToken != nil {
				onToken(chunk.Message.Content)
			}
		}
		if chunk.Done {
			stats.EvalCount = chunk.EvalCount
			if chunk.EvalDuration > 0 && chunk.EvalCount > 0 {
				stats.TokensPerSec = float64(chunk.EvalCount) / (float64(chunk.EvalDuration) / 1e9)
			}
		}
	}
	stats.Seconds = time.Since(start).Seconds()
	if stats.TokensPerSec == 0 && stats.Seconds > 0 && full.Len() > 0 {
		stats.TokensPerSec = float64(len(strings.Fields(full.String()))) / stats.Seconds
	}
	return full.String(), stats, sc.Err()
}

// collectLlama streams a llama.cpp (OpenAI-compatible) chat.
func collectLlama(client *http.Client, baseURL, model string, msgs []Message, temp float64, onToken func(string)) (string, chatStats, error) {
	start := time.Now()
	payload := map[string]any{
		"model": model, "messages": msgs, "stream": true, "temperature": temp,
	}
	b, _ := json.Marshal(payload)
	resp, err := client.Post(baseURL+"/v1/chat/completions", "application/json", bytes.NewReader(b))
	if err != nil {
		return "", chatStats{}, fmt.Errorf("llama.cpp engine not reachable at %s — press Start Engine for this GGUF first", baseURL)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return "", chatStats{}, fmt.Errorf("engine error %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var full strings.Builder
	stats := chatStats{Engine: "llama.cpp", Model: model}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *struct {
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content != "" {
				full.WriteString(ch.Delta.Content)
				if onToken != nil {
					onToken(ch.Delta.Content)
				}
			}
		}
		if chunk.Usage != nil {
			stats.EvalCount = chunk.Usage.CompletionTokens
		}
	}
	stats.Seconds = time.Since(start).Seconds()
	if stats.Seconds > 0 {
		toks := stats.EvalCount
		if toks == 0 {
			toks = len(strings.Fields(full.String()))
		}
		if toks > 0 {
			stats.TokensPerSec = float64(toks) / stats.Seconds
		}
	}
	return full.String(), stats, sc.Err()
}

// --- HTTP API --------------------------------------------------------------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(v)
}

type modelView struct {
	CatalogEntry
	Ready       bool       `json:"ready"`
	Source      string     `json:"source"` // gguf | ollama | both | waiting
	GGUF        *GGUFFile  `json:"gguf,omitempty"`
	AllGGUF     []GGUFFile `json:"all_gguf,omitempty"`
	OllamaName  string     `json:"ollama_name,omitempty"`
	EngineReady bool       `json:"engine_ready"`
}

func (a *App) modelViews() ([]modelView, []GGUFFile, []ollamaModel, bool) {
	files := a.scanGGUF()
	ollama, ollamaOnline := a.ollamaModels()
	byCatalog := map[string][]GGUFFile{}
	var custom []GGUFFile
	for _, f := range files {
		if f.CatalogID != "" {
			byCatalog[f.CatalogID] = append(byCatalog[f.CatalogID], f)
		} else {
			custom = append(custom, f)
		}
	}
	ollamaByCatalog := map[string]string{}
	var ollamaCustom []ollamaModel
	for _, m := range ollama {
		if c := matchOllamaName(m.Name); c != nil {
			if _, ok := ollamaByCatalog[c.ID]; !ok {
				ollamaByCatalog[c.ID] = m.Name
			}
		} else {
			ollamaCustom = append(ollamaCustom, m)
		}
	}
	engineReady := a.engineBinary() != ""
	var views []modelView
	for _, c := range catalog {
		v := modelView{CatalogEntry: c, Source: "waiting", EngineReady: engineReady}
		if gs := byCatalog[c.ID]; len(gs) > 0 {
			g := gs[0]
			v.GGUF = &g
			v.AllGGUF = gs
		}
		if name, ok := ollamaByCatalog[c.ID]; ok {
			v.OllamaName = name
		}
		switch {
		case v.GGUF != nil && v.OllamaName != "":
			v.Source, v.Ready = "both", true
		case v.GGUF != nil:
			v.Source, v.Ready = "gguf", true
		case v.OllamaName != "":
			v.Source, v.Ready = "ollama", true
		}
		views = append(views, v)
	}
	for _, f := range custom {
		g := f
		views = append(views, modelView{
			CatalogEntry: CatalogEntry{
				ID: "custom:" + f.Name, Name: strings.TrimSuffix(f.Name, filepath.Ext(f.Name)),
				Role: "Custom GGUF found on this PC", Identity: f.Name,
				System:     sys(strings.TrimSuffix(f.Name, filepath.Ext(f.Name)), ""),
				StatusNote: "Custom model file. It runs offline with the bundled engine or Ollama.",
				Expected:   f.Name, Ctx: 4096, Temp: 0.7,
			},
			Ready: true, Source: "gguf", GGUF: &g, AllGGUF: []GGUFFile{f}, EngineReady: engineReady,
		})
	}
	for _, m := range ollamaCustom {
		views = append(views, modelView{
			CatalogEntry: CatalogEntry{
				ID: "ollama:" + m.Name, Name: m.Name,
				Role: "Model already installed in Ollama", Identity: m.Name,
				System:     "You are a helpful assistant. Answer in the user's language (English, Bangla or Banglish).",
				StatusNote: "Runs offline through your local Ollama.",
				Expected:   m.Name, Ctx: 4096, Temp: 0.7,
			},
			Ready: true, Source: "ollama", OllamaName: m.Name, EngineReady: engineReady,
		})
	}
	return views, files, ollama, ollamaOnline
}

type chatRequest struct {
	CatalogID  string    `json:"catalog_id"`
	Engine     string    `json:"engine"` // auto | ollama | llama
	OllamaName string    `json:"ollama_name"`
	GGUFPath   string    `json:"gguf_path"`
	Messages   []Message `json:"messages"`
	Temp       *float64  `json:"temperature"`
	Ctx        int       `json:"ctx"`
}

// resolveChat picks the real engine. Auto order: already-running managed
// engine for this GGUF -> Ollama model -> start bundled engine for GGUF.
func (a *App) runChat(req chatRequest, onToken func(string)) (string, chatStats, error) {
	entry := catalogByID(req.CatalogID)
	temp, ctx := 0.7, 4096
	system := ""
	if entry != nil {
		temp, ctx, system = entry.Temp, entry.Ctx, entry.System
		if req.OllamaName == "" {
			if models, online := a.ollamaModels(); online {
				for _, m := range models {
					if c := matchOllamaName(m.Name); c != nil && c.ID == entry.ID {
						req.OllamaName = m.Name
						break
					}
				}
			}
		}
		if req.GGUFPath == "" {
			for _, f := range a.scanGGUF() {
				if f.CatalogID == entry.ID {
					req.GGUFPath = f.Path
					break
				}
			}
		}
	}
	if req.Temp != nil {
		temp = *req.Temp
	}
	if req.Ctx > 0 {
		ctx = req.Ctx
	}
	msgs := req.Messages
	hasSystem := len(msgs) > 0 && msgs[0].Role == "system"
	if system != "" && !hasSystem {
		msgs = append([]Message{{Role: "system", Content: system}}, msgs...)
	}
	if len(msgs) == 0 {
		return "", chatStats{}, fmt.Errorf("no message given")
	}
	engine := strings.ToLower(req.Engine)
	if engine == "" {
		engine = "auto"
	}
	modelLabel := req.CatalogID
	if entry != nil {
		modelLabel = entry.Name
	}

	tryLlama := func() (string, chatStats, error) {
		if req.GGUFPath == "" {
			return "", chatStats{}, fmt.Errorf("no GGUF file found for this model. Copy its .gguf into the models folder, then press Rescan")
		}
		a.mu.Lock()
		running := a.llamaCmd != nil && a.llamaGGUF == req.GGUFPath
		a.mu.Unlock()
		if !running || !a.llamaHealthy() {
			if err := a.startLlama(req.GGUFPath, ctx, 0); err != nil {
				return "", chatStats{}, err
			}
		}
		return collectLlama(a.client, a.llamaURL, modelLabel, msgs, temp, onToken)
	}
	tryOllama := func() (string, chatStats, error) {
		if req.OllamaName == "" {
			return "", chatStats{}, fmt.Errorf("this model is not installed in Ollama. Use Register to Ollama with its GGUF, or run it with the bundled engine")
		}
		return collectOllama(a.client, a.ollamaURL, req.OllamaName, msgs, temp, ctx, onToken)
	}

	switch engine {
	case "llama":
		return tryLlama()
	case "ollama":
		return tryOllama()
	default: // auto
		a.mu.Lock()
		managedForThis := a.llamaCmd != nil && req.GGUFPath != "" && a.llamaGGUF == req.GGUFPath
		a.mu.Unlock()
		if managedForThis && a.llamaHealthy() {
			return tryLlama()
		}
		if req.OllamaName != "" {
			if _, online := a.ollamaModels(); online {
				return tryOllama()
			}
		}
		if req.GGUFPath != "" {
			return tryLlama()
		}
		if req.OllamaName != "" {
			return tryOllama() // gives the clear "start Ollama" error
		}
		return "", chatStats{}, fmt.Errorf("model is not on this PC yet. Copy its .gguf into the models folder (see the model card for the expected file), then press Rescan")
	}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; connect-src 'self'")
		_, _ = w.Write(uiHTML)
	})

	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(logoPNG)
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		_, files, ollama, online := a.modelViews()
		a.mu.Lock()
		managed, managedGGUF := a.llamaCmd != nil, a.llamaGGUF
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{
			"app": "Qodora AI", "version": version,
			"offline": true, "bind": "127.0.0.1 only — nothing leaves this PC",
			"os": runtime.GOOS, "arch": runtime.GOARCH, "cpu_threads": runtime.NumCPU(),
			"base_dir": a.baseDir, "scan_folders": a.scanFolders(),
			"gguf_found": len(files),
			"ollama":     map[string]any{"online": online, "url": a.ollamaURL, "models": len(ollama)},
			"engine": map[string]any{
				"bundled_binary": a.engineBinary(), "ready": a.engineBinary() != "",
				"managed_running": managed && a.llamaHealthy(), "managed_gguf": managedGGUF, "url": a.llamaURL,
			},
		})
	})

	mux.HandleFunc("/api/about", func(w http.ResponseWriter, r *http.Request) {
		names := []string{}
		for _, c := range catalog {
			names = append(names, c.Name)
		}
		writeJSON(w, 200, map[string]any{
			"name": "Qodora AI", "product": "Qodora AI — Offline Model Studio",
			"version":                   version,
			"designed_and_developed_by": "Shiboshree Roy",
			"company":                   "Qodora Software Solution Service",
			"what_it_does":              "Runs all of Shiboshree Roy's AI models offline on this Windows PC from GGUF files (bundled llama.cpp engine) or local Ollama. No internet, no cloud, binds 127.0.0.1 only.",
			"can_do": []string{
				"Streaming offline chat (English/Bangla/Banglish) with every catalogued model",
				"Upload GGUF files inside the software (button or drag-and-drop, progress bar, GGUF header check)",
				"Auto-scan models folder + custom folders for .gguf files",
				"Bundled llama.cpp engine: run GGUF directly, no Ollama needed",
				"Ollama support + one-click Register to Ollama with identity Modelfile",
				"Identity test with tokens/second",
				"Temperature/context controls, start/stop engine",
				"OpenAI-compatible local API /v1/chat/completions and /v1/models",
				"Local-only chat history",
			},
			"models": names,
			"how_to_use": []string{
				"Upload a .gguf file inside Qodora AI (Upload GGUF button or drag-and-drop), or copy it into the models folder",
				"Double-click QodoraAI.exe and keep its window open",
				"Click a green READY model and chat; press Rescan after adding files",
			},
			"limits":  "GGUF chat models only; weights are private files not bundled in the zip; CPU speed on i5/16GB; Bongo-AGI base is Qwen Research non-commercial.",
			"credits": "llama.cpp engine (MIT, ggml-org); Ollama optional and separate.",
		})
	})

	mux.HandleFunc("/api/models", func(w http.ResponseWriter, r *http.Request) {
		views, _, _, _ := a.modelViews()
		writeJSON(w, 200, map[string]any{"models": views})
	})

	// Upload a GGUF file from inside the software. Streams straight to disk
	// (multi-GB safe, never loaded into RAM), verifies the GGUF magic bytes,
	// and saves into the models folder next to the exe so the model becomes
	// READY immediately. Localhost only, like everything else here.
	mux.HandleFunc("/api/upload-gguf", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		replace := r.URL.Query().Get("replace") == "1"
		mr, err := r.MultipartReader()
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "expected a file upload (multipart form)"})
			return
		}
		modelsDir := filepath.Join(a.baseDir, "models")
		if err := os.MkdirAll(modelsDir, 0755); err != nil {
			writeJSON(w, 500, map[string]any{"error": "cannot create models folder: " + err.Error()})
			return
		}
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": "upload read failed: " + err.Error()})
				return
			}
			if part.FormName() != "file" || part.FileName() == "" {
				continue
			}
			name := filepath.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
			if !strings.HasSuffix(strings.ToLower(name), ".gguf") {
				writeJSON(w, 400, map[string]any{"error": "only .gguf model files can be uploaded. Got: " + name})
				return
			}
			dest := filepath.Join(modelsDir, name)
			if _, err := os.Stat(dest); err == nil && !replace {
				writeJSON(w, 409, map[string]any{
					"error":  name + " already exists in the models folder.",
					"exists": true,
					"file":   name,
					"hint":   "Upload again and confirm Replace, or rename the file.",
				})
				return
			}
			tmp := dest + ".part"
			out, err := os.Create(tmp)
			if err != nil {
				writeJSON(w, 500, map[string]any{"error": "cannot write to models folder: " + err.Error()})
				return
			}
			// Read the first bytes first: a real GGUF starts with "GGUF".
			head := make([]byte, 4)
			nHead, _ := io.ReadFull(part, head)
			if nHead < 4 || string(head) != "GGUF" {
				out.Close()
				os.Remove(tmp)
				writeJSON(w, 400, map[string]any{"error": name + " is not a real GGUF file (missing GGUF header). Upload the exported .gguf model file."})
				return
			}
			if _, err := out.Write(head); err != nil {
				out.Close()
				os.Remove(tmp)
				writeJSON(w, 500, map[string]any{"error": "write failed (disk full?): " + err.Error()})
				return
			}
			written, err := io.Copy(out, part)
			closeErr := out.Close()
			if err != nil || closeErr != nil {
				os.Remove(tmp)
				msg := "upload interrupted"
				if err != nil {
					msg = err.Error()
				} else if closeErr != nil {
					msg = closeErr.Error()
				}
				writeJSON(w, 500, map[string]any{"error": "upload failed, partial file deleted: " + msg})
				return
			}
			total := written + 4
			if total < 1024 {
				os.Remove(tmp)
				writeJSON(w, 400, map[string]any{"error": name + " is too small to be a model (" + humanSize(total) + ")."})
				return
			}
			if err := os.Rename(tmp, dest); err != nil {
				// Windows rename cannot overwrite; remove old first when replacing.
				if replace {
					_ = os.Remove(dest)
					err = os.Rename(tmp, dest)
				}
				if err != nil {
					os.Remove(tmp)
					writeJSON(w, 500, map[string]any{"error": "could not finish saving the file: " + err.Error()})
					return
				}
			}
			abs, _ := filepath.Abs(dest)
			g := GGUFFile{Path: abs, Name: name, SizeBytes: total, SizeHuman: humanSize(total)}
			matched := ""
			if c := matchCatalog(name); c != nil {
				g.CatalogID = c.ID
				matched = c.Name
			}
			views, _, _, _ := a.modelViews()
			writeJSON(w, 200, map[string]any{
				"ok": true, "file": g, "matched_model": matched,
				"message": "Uploaded " + name + " (" + g.SizeHuman + ") into the models folder. It is READY now.",
				"models":  views,
			})
			return
		}
		writeJSON(w, 400, map[string]any{"error": "no file found in the upload"})
	})

	mux.HandleFunc("/api/folders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var req struct {
			Folder string `json:"folder"`
		}
		if readJSON(r, &req) != nil || strings.TrimSpace(req.Folder) == "" {
			writeJSON(w, 400, map[string]any{"error": "give a folder path, e.g. D:\\Models"})
			return
		}
		if st, err := os.Stat(req.Folder); err != nil || !st.IsDir() {
			writeJSON(w, 400, map[string]any{"error": "folder not found on this PC: " + req.Folder})
			return
		}
		a.mu.Lock()
		a.settings.Folders = append(a.settings.Folders, req.Folder)
		a.saveSettings()
		a.mu.Unlock()
		views, _, _, _ := a.modelViews()
		writeJSON(w, 200, map[string]any{"ok": true, "scan_folders": a.scanFolders(), "models": views})
	})

	mux.HandleFunc("/api/engine/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GGUFPath string `json:"gguf_path"`
			Ctx      int    `json:"ctx"`
			Threads  int    `json:"threads"`
		}
		if readJSON(r, &req) != nil || req.GGUFPath == "" {
			writeJSON(w, 400, map[string]any{"error": "gguf_path required"})
			return
		}
		if err := a.startLlama(req.GGUFPath, req.Ctx, req.Threads); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "gguf": req.GGUFPath, "url": a.llamaURL})
	})

	mux.HandleFunc("/api/engine/stop", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		a.stopLlamaLocked()
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/ollama/register", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CatalogID string `json:"catalog_id"`
			GGUFPath  string `json:"gguf_path"`
			Name      string `json:"name"`
		}
		if readJSON(r, &req) != nil || req.GGUFPath == "" {
			writeJSON(w, 400, map[string]any{"error": "gguf_path required"})
			return
		}
		if _, err := os.Stat(req.GGUFPath); err != nil {
			writeJSON(w, 400, map[string]any{"error": "GGUF file not found: " + req.GGUFPath})
			return
		}
		name := req.Name
		system := ""
		if e := catalogByID(req.CatalogID); e != nil {
			system = e.System
			if name == "" && len(e.OllamaNames) > 0 {
				name = e.OllamaNames[0]
			}
		}
		if name == "" {
			name = strings.ToLower(strings.TrimSuffix(filepath.Base(req.GGUFPath), filepath.Ext(req.GGUFPath)))
		}
		// Always write a Modelfile the user can inspect/use manually.
		mfDir := filepath.Join(a.dataDir, "modelfiles")
		_ = os.MkdirAll(mfDir, 0755)
		mf := fmt.Sprintf("FROM %s\n", req.GGUFPath)
		if system != "" {
			mf += fmt.Sprintf("SYSTEM \"\"\"%s\"\"\"\n", system)
		}
		mfPath := filepath.Join(mfDir, name+".Modelfile")
		_ = os.WriteFile(mfPath, []byte(mf), 0644)

		payload := map[string]any{"model": name, "from": req.GGUFPath, "stream": false}
		if system != "" {
			payload["system"] = system
		}
		b, _ := json.Marshal(payload)
		resp, err := a.client.Post(a.ollamaURL+"/api/create", "application/json", bytes.NewReader(b))
		if err != nil {
			writeJSON(w, 502, map[string]any{
				"error":      "Ollama is not running. Start Ollama, or run this GGUF directly with the bundled engine (Start Engine). Modelfile saved for manual use.",
				"modelfile":  mfPath,
				"manual_cmd": "ollama create " + name + " -f \"" + mfPath + "\"",
			})
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4000))
		if resp.StatusCode != 200 {
			writeJSON(w, 502, map[string]any{
				"error":      "Ollama refused the create request (older Ollama may not accept a GGUF path). Use the manual command, or the bundled engine.",
				"detail":     strings.TrimSpace(string(body)),
				"modelfile":  mfPath,
				"manual_cmd": "ollama create " + name + " -f \"" + mfPath + "\"",
			})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "ollama_name": name, "modelfile": mfPath})
	})

	// Streaming chat for the UI (Server-Sent Events).
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var req chatRequest
		if readJSON(r, &req) != nil {
			writeJSON(w, 400, map[string]any{"error": "bad JSON"})
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			writeJSON(w, 500, map[string]any{"error": "streaming not supported"})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		send := func(v any) {
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		_, stats, err := a.runChat(req, func(tok string) { send(map[string]any{"token": tok}) })
		if err != nil {
			send(map[string]any{"error": err.Error()})
			return
		}
		send(map[string]any{"done": true, "stats": stats})
	})

	// Identity test: fixed prompt, full answer + speed, no streaming.
	mux.HandleFunc("/api/test-identity", func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if readJSON(r, &req) != nil {
			writeJSON(w, 400, map[string]any{"error": "bad JSON"})
			return
		}
		req.Messages = []Message{{Role: "user", Content: "Who are you? Answer with your name and who designed and developed you, in one line."}}
		answer, stats, err := a.runChat(req, nil)
		if err != nil {
			writeJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		expected := ""
		pass := false
		if e := catalogByID(req.CatalogID); e != nil {
			expected = e.Identity
			namePart := strings.Split(e.Identity, " — ")[0]
			pass = strings.Contains(strings.ToLower(answer), strings.ToLower(namePart)) &&
				strings.Contains(strings.ToLower(answer), "shiboshree roy")
		}
		writeJSON(w, 200, map[string]any{
			"answer": strings.TrimSpace(answer), "expected": expected,
			"identity_pass": pass, "stats": stats,
		})
	})

	// Chat history (local JSON file only).
	historyPath := filepath.Join(a.dataDir, "history.json")
	mux.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			b, err := os.ReadFile(historyPath)
			if err != nil {
				writeJSON(w, 200, map[string]any{"chats": []any{}})
				return
			}
			var chats []json.RawMessage
			if json.Unmarshal(b, &chats) != nil {
				chats = []json.RawMessage{}
			}
			writeJSON(w, 200, map[string]any{"chats": chats})
		case http.MethodPost:
			var req struct {
				Chats []json.RawMessage `json:"chats"`
			}
			if readJSON(r, &req) != nil {
				writeJSON(w, 400, map[string]any{"error": "bad JSON"})
				return
			}
			if len(req.Chats) > 100 {
				req.Chats = req.Chats[:100]
			}
			b, _ := json.MarshalIndent(req.Chats, "", "  ")
			if err := os.WriteFile(historyPath, b, 0644); err != nil {
				writeJSON(w, 500, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "saved": len(req.Chats)})
		default:
			writeJSON(w, 405, map[string]any{"error": "GET or POST"})
		}
	})

	// OpenAI-compatible local API for his Laravel / other apps.
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		views, _, _, _ := a.modelViews()
		var data []map[string]any
		for _, v := range views {
			if v.Ready {
				data = append(data, map[string]any{"id": v.ID, "object": "model", "owned_by": "shiboshree-roy"})
			}
		}
		if data == nil {
			data = []map[string]any{}
		}
		writeJSON(w, 200, map[string]any{"object": "list", "data": data})
	})

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var req struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
			Stream   bool      `json:"stream"`
			Temp     *float64  `json:"temperature"`
		}
		if readJSON(r, &req) != nil || req.Model == "" {
			writeJSON(w, 400, map[string]any{"error": map[string]any{"message": "model and messages required"}})
			return
		}
		chatReq := chatRequest{CatalogID: req.Model, Messages: req.Messages, Temp: req.Temp, Engine: "auto"}
		if strings.HasPrefix(req.Model, "ollama:") {
			chatReq.CatalogID = ""
			chatReq.OllamaName = strings.TrimPrefix(req.Model, "ollama:")
		}
		id := fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
		if req.Stream {
			fl, _ := w.(http.Flusher)
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			_, _, err := a.runChat(chatReq, func(tok string) {
				chunk := map[string]any{
					"id": id, "object": "chat.completion.chunk", "model": req.Model,
					"choices": []map[string]any{{"index": 0, "delta": map[string]any{"content": tok}, "finish_reason": nil}},
				}
				b, _ := json.Marshal(chunk)
				fmt.Fprintf(w, "data: %s\n\n", b)
				if fl != nil {
					fl.Flush()
				}
			})
			if err != nil {
				b, _ := json.Marshal(map[string]any{"error": map[string]any{"message": err.Error()}})
				fmt.Fprintf(w, "data: %s\n\n", b)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
			if fl != nil {
				fl.Flush()
			}
			return
		}
		answer, stats, err := a.runChat(chatReq, nil)
		if err != nil {
			writeJSON(w, 502, map[string]any{"error": map[string]any{"message": err.Error()}})
			return
		}
		writeJSON(w, 200, map[string]any{
			"id": id, "object": "chat.completion", "model": req.Model,
			"choices": []map[string]any{{
				"index":         0,
				"message":       map[string]any{"role": "assistant", "content": answer},
				"finish_reason": "stop",
			}},
			"usage":    map[string]any{"completion_tokens": stats.EvalCount},
			"x_qodora": map[string]any{"engine": stats.Engine, "tokens_per_sec": stats.TokensPerSec, "offline": true},
		})
	})

	return mux
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func main() {
	port := flag.Int("port", 8765, "local UI/API port (127.0.0.1 only)")
	noBrowser := flag.Bool("no-browser", false, "do not open the browser automatically")
	ollamaURL := flag.String("ollama", "http://127.0.0.1:11434", "local Ollama URL")
	modelsDir := flag.String("models", "", "extra folder to scan for .gguf files")
	flag.Parse()

	base := exeDir()
	dataDir := filepath.Join(base, "data")
	_ = os.MkdirAll(dataDir, 0755)
	_ = os.MkdirAll(filepath.Join(base, "models"), 0755)

	app := &App{
		baseDir:   base,
		dataDir:   dataDir,
		ollamaURL: strings.TrimRight(*ollamaURL, "/"),
		llamaURL:  "http://127.0.0.1:18080",
		client:    &http.Client{Timeout: 0}, // streaming chats can be long on CPU
	}
	app.loadSettings()
	if *modelsDir != "" {
		app.settings.Folders = append(app.settings.Folders, *modelsDir)
	}

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("Port %d is busy. Close the other copy of Qodora AI, or run with -port 8766\n", *port)
		fmt.Println("Press Enter to exit.")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		os.Exit(1)
	}
	url := "http://" + addr + "/"
	fmt.Println("============================================================")
	fmt.Println(" Qodora AI — Offline Model Studio v" + version)
	fmt.Println(" Designed and developed by Shiboshree Roy")
	fmt.Println("============================================================")
	fmt.Println(" UI + local API :", url)
	fmt.Println(" Models folder  :", filepath.Join(base, "models"), " <- copy .gguf files here")
	fmt.Println(" Ollama         :", app.ollamaURL, "(optional)")
	fmt.Println(" Bundled engine :", app.engineBinary())
	fmt.Println(" Offline        : binds 127.0.0.1 only, no internet needed")
	fmt.Println(" Keep this window open. Press Ctrl+C to stop.")
	fmt.Println("============================================================")
	if !*noBrowser {
		go func() {
			time.Sleep(600 * time.Millisecond)
			openBrowser(url)
		}()
	}
	srv := &http.Server{Handler: app.routes()}
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Println("Server error:", err)
		os.Exit(1)
	}
}
