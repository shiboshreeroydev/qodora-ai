package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCatalogMatch(t *testing.T) {
	cases := map[string]string{
		"raksha-agi-v1.0-q4_k_m.gguf":        "raksha-agi-v1",
		"bongo-agi-v2-q4_k_m.gguf":           "bongo-agi-v2",
		"bongo-agi-v1-q4_k_m.gguf":           "bongo-agi-v1",
		"dark-gpt-q4_k_m.gguf":               "dark-gpt",
		"mariana-snailfish-v12-q4_k_m.gguf":  "mariana-snailfish",
		"netsathi-v3-q8_0.gguf":              "netsathi",
		"spark-x2.6-1.7b-q4_k_m.gguf":        "spark-x26",
		"Qwen3-4B-Instruct-2507-Q4_K_M.gguf": "", // plain base must NOT claim to be Dark_GPT
		"random-model.gguf":                  "",
	}
	for file, want := range cases {
		got := ""
		if c := matchCatalog(file); c != nil {
			got = c.ID
		}
		if got != want {
			t.Errorf("%s: got %q want %q", file, got, want)
		}
	}
	if len(catalog) < 12 {
		t.Errorf("catalog too small: %d models", len(catalog))
	}
	for _, c := range catalog {
		if !strings.Contains(c.Identity, "Shiboshree Roy") {
			t.Errorf("%s identity missing designer: %s", c.ID, c.Identity)
		}
	}
}

func TestScanGGUF(t *testing.T) {
	dir := t.TempDir()
	models := filepath.Join(dir, "models")
	if err := os.MkdirAll(models, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"raksha-agi-v1.0-q4_k_m.gguf", "custom.gguf", "ignore.txt"} {
		if err := os.WriteFile(filepath.Join(models, name), []byte("GGUF-fake"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	app := &App{baseDir: dir, dataDir: dir, ollamaURL: "http://127.0.0.1:1", llamaURL: "http://127.0.0.1:2"}
	files := app.scanGGUF()
	if len(files) != 2 {
		t.Fatalf("want 2 gguf, got %d: %+v", len(files), files)
	}
	views, _, _, _ := app.modelViews()
	ready := map[string]bool{}
	for _, v := range views {
		ready[v.ID] = v.Ready
	}
	if !ready["raksha-agi-v1"] {
		t.Error("raksha should be ready from GGUF")
	}
	if ready["mariana-snailfish"] {
		t.Error("mariana has no file here, must be waiting")
	}
}

func TestCollectOllamaStreaming(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, `{"message":{"content":"Raksha-AGI — designed "},"done":false}`)
		fmt.Fprintln(w, `{"message":{"content":"and developed by Shiboshree Roy"},"done":true,"eval_count":10,"eval_duration":1000000000}`)
	}))
	defer srv.Close()
	var tokens []string
	answer, stats, err := collectOllama(&http.Client{Timeout: 5 * time.Second}, srv.URL, "raksha-agi",
		[]Message{{Role: "user", Content: "Who are you?"}}, 0.5, 4096,
		func(tok string) { tokens = append(tokens, tok) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer, "Shiboshree Roy") || len(tokens) != 2 {
		t.Errorf("bad stream: %q tokens=%v", answer, tokens)
	}
	if stats.TokensPerSec != 10 {
		t.Errorf("want 10 tok/s, got %v", stats.TokensPerSec)
	}
}

func TestCollectLlamaStreaming(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"Bongo-AGI "}}]}`)
		fmt.Fprintln(w)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"ready"}}],"usage":{"completion_tokens":4}}`)
		fmt.Fprintln(w)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer srv.Close()
	answer, stats, err := collectLlama(&http.Client{Timeout: 5 * time.Second}, srv.URL, "Bongo-AGI v1.0",
		[]Message{{Role: "user", Content: "hi"}}, 0.7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer != "Bongo-AGI ready" || stats.Engine != "llama.cpp" || stats.EvalCount != 4 {
		t.Errorf("bad llama stream: %q %+v", answer, stats)
	}
}

func TestAboutAndModelsEndpoints(t *testing.T) {
	dir := t.TempDir()
	app := &App{baseDir: dir, dataDir: dir, ollamaURL: "http://127.0.0.1:1",
		llamaURL: "http://127.0.0.1:2", client: &http.Client{Timeout: 5 * time.Second}}
	srv := httptest.NewServer(app.routes())
	defer srv.Close()
	for path, want := range map[string]string{
		"/api/about":  "Shiboshree Roy",
		"/api/models": "Mariana_Snailfish",
		"/api/status": "Qodora AI",
		"/":           "Qodora AI",
		"/v1/models":  "list",
	} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 1<<20)
		n, _ := resp.Body.Read(buf)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(string(buf[:n]), want) {
			t.Errorf("%s: status %d, missing %q", path, resp.StatusCode, want)
		}
	}
	// Logo must be served (About + header use it).
	resp, err := http.Get(srv.URL + "/logo.png")
	if err != nil || resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" {
		t.Errorf("logo.png not served correctly: %v", err)
	}
	resp.Body.Close()
}

func TestUploadGGUF(t *testing.T) {
	dir := t.TempDir()
	app := &App{baseDir: dir, dataDir: dir, ollamaURL: "http://127.0.0.1:1",
		llamaURL: "http://127.0.0.1:2", client: &http.Client{Timeout: 5 * time.Second}}
	srv := httptest.NewServer(app.routes())
	defer srv.Close()

	upload := func(name string, content []byte, query string) (int, string) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write(content)
		_ = mw.Close()
		resp, err := http.Post(srv.URL+"/api/upload-gguf"+query, mw.FormDataContentType(), &buf)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	good := append([]byte("GGUF"), make([]byte, 4096)...)
	code, body := upload("raksha-agi-v1.0-q4_k_m.gguf", good, "")
	if code != 200 || !strings.Contains(body, "Raksha-AGI") {
		t.Fatalf("valid upload: %d %s", code, body)
	}
	if _, err := os.Stat(filepath.Join(dir, "models", "raksha-agi-v1.0-q4_k_m.gguf")); err != nil {
		t.Fatal("uploaded file not saved in models folder:", err)
	}
	// Duplicate without replace -> 409; with replace -> 200.
	if code, _ := upload("raksha-agi-v1.0-q4_k_m.gguf", good, ""); code != 409 {
		t.Errorf("duplicate upload want 409 got %d", code)
	}
	if code, _ := upload("raksha-agi-v1.0-q4_k_m.gguf", good, "?replace=1"); code != 200 {
		t.Errorf("replace upload want 200 got %d", code)
	}
	// Fake GGUF (bad magic) and wrong extension are rejected, nothing saved.
	if code, _ := upload("fake.gguf", []byte("NOPE-not-a-model-padding-padding"), ""); code != 400 {
		t.Errorf("bad magic want 400 got %d", code)
	}
	if code, _ := upload("model.bin", good, ""); code != 400 {
		t.Errorf("wrong extension want 400 got %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "models", "fake.gguf")); !os.IsNotExist(err) {
		t.Error("fake gguf must not be saved")
	}
	// Path traversal in filename is stripped to the models folder.
	if code, _ := upload("../../evil.gguf", good, ""); code != 200 {
		t.Errorf("traversal-name upload want 200 (sanitized) got %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "models", "evil.gguf")); err != nil {
		t.Error("sanitized upload should land in models folder:", err)
	}
}
