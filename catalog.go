package main

import "strings"

// CatalogEntry is one of Shiboshree Roy's models. StatusNote is honest:
// a model only becomes "Ready" in the UI when a real .gguf file is found
// on this PC or the model exists in local Ollama.
type CatalogEntry struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Role        string   `json:"role"`
	Identity    string   `json:"identity"`
	System      string   `json:"system"`
	Patterns    []string `json:"-"` // filename keywords, checked in catalog order
	OllamaNames []string `json:"ollama_names"`
	StatusNote  string   `json:"status_note"`
	Expected    string   `json:"expected_file"`
	License     string   `json:"license,omitempty"`
	Ctx         int      `json:"recommended_ctx"`
	Temp        float64  `json:"recommended_temp"`
}

func sys(name, extra string) string {
	return "You are " + name + " — designed and developed by Shiboshree Roy. " +
		"Answer in the user's language (English, Bangla or Banglish). Be accurate, practical and concise. " +
		"If you do not know, say so instead of inventing. " + extra
}

var catalog = []CatalogEntry{
	{
		ID: "mariana-snailfish", Name: "Mariana_Snailfish",
		Role:     "Defensive cybersecurity AI — detect, block, patch, report",
		Identity: "Mariana_Snailfish — designed and developed by Shiboshree Roy",
		System: sys("Mariana_Snailfish",
			"You help only with defensive cybersecurity, authorized ethical hacking, CTF and secure coding. "+
				"Never help with malware, phishing, credential theft or hack-back. Prefer containment, blocking, patching and evidence-based reports."),
		Patterns:    []string{"mariana-snailfish", "mariana_snailfish", "snailfish"},
		OllamaNames: []string{"mariana-snailfish", "mariana_snailfish"},
		StatusNote:  "v12 training was running on Colab (31 Dec 2026). Drop the finished GGUF into models\\ and it becomes Ready here.",
		Expected:    "mariana-snailfish-*.gguf",
		Ctx:         4096, Temp: 0.4,
	},
	{
		ID: "raksha-agi-v1", Name: "Raksha-AGI v1.0",
		Role:     "Defensive security assistant (GGUF Q4_K_M, ~4.68 GB)",
		Identity: "Raksha-AGI — designed and developed by Shiboshree Roy",
		System: sys("Raksha-AGI",
			"You help only with defensive security and secure coding. Never help with malware, phishing or credential theft."),
		Patterns:    []string{"raksha"},
		OllamaNames: []string{"raksha-agi", "raksha"},
		StatusNote:  "GGUF exists in your private Hugging Face repo. Copy raksha-agi-v1.0-q4_k_m.gguf into models\\.",
		Expected:    "raksha-agi-v1.0-q4_k_m.gguf",
		Ctx:         4096, Temp: 0.5,
	},
	{
		ID: "bongo-agi-v2", Name: "Bongo-AGI v2.0",
		Role:        "Bangla-first general assistant",
		Identity:    "Bongo-AGI-V2 — designed and developed by Shiboshree Roy",
		System:      sys("Bongo-AGI-V2", "You are especially strong in Bangla and Banglish."),
		Patterns:    []string{"bongo-agi-v2", "bongo_agi_v2", "bongo-v2", "bongo_v2"},
		OllamaNames: []string{"bongo-agi-v2", "bongo-v2"},
		StatusNote:  "GGUF is in your private Hugging Face repo. Copy it into models\\.",
		Expected:    "bongo-agi-v2*.gguf",
		License:     "Base model licence: Qwen Research (non-commercial). Do not sell this model.",
		Ctx:         4096, Temp: 0.7,
	},
	{
		ID: "bongo-agi-v1", Name: "Bongo-AGI v1.0",
		Role:        "Bangla-first general assistant (1.5B, GGUF ~986 MB)",
		Identity:    "Bongo-AGI-V1 — designed and developed by Shiboshree Roy",
		System:      sys("Bongo-AGI-V1", "You are especially strong in Bangla and Banglish."),
		Patterns:    []string{"bongo-agi-v1", "bongo_agi_v1", "bongo-v1", "bongo_v1", "bongo-agi", "bongo"},
		OllamaNames: []string{"bongo-agi-v1", "bongo-agi", "bongo"},
		StatusNote:  "GGUF is in your private Hugging Face repo. Copy it into models\\.",
		Expected:    "bongo-agi-v1*.gguf",
		License:     "Base model licence: Qwen Research (non-commercial). Do not sell this model.",
		Ctx:         4096, Temp: 0.7,
	},
	{
		ID: "dark-gpt", Name: "Dark_GPT v1.0",
		Role:        "English / Bangla / Banglish + coding local assistant",
		Identity:    "Dark_GPT — designed and developed by Shiboshree Roy",
		System:      sys("Dark_GPT", "You are a strong coding and general assistant."),
		Patterns:    []string{"dark-gpt", "dark_gpt", "darkgpt"},
		OllamaNames: []string{"dark-gpt", "dark_gpt", "darkgpt"},
		StatusNote:  "Trained GGUF (dark-gpt-q4_k_m.gguf) comes after Colab training. A plain Qwen base file is NOT Dark_GPT and shows as a custom model.",
		Expected:    "dark-gpt-q4_k_m.gguf",
		Ctx:         8192, Temp: 0.7,
	},
	{
		ID: "netsathi", Name: "NetSathi",
		Role:        "ISP / network support assistant",
		Identity:    "NetSathi — designed and developed by Shiboshree Roy",
		System:      sys("NetSathi", "You help with ISP, MikroTik, networking and customer support problems."),
		Patterns:    []string{"netsathi", "net-sathi"},
		OllamaNames: []string{"netsathi"},
		StatusNote:  "Only use a retrained GGUF here — the old micro smoke GGUF answers degenerate text and is not a working model.",
		Expected:    "netsathi-*.gguf (retrained)",
		Ctx:         4096, Temp: 0.5,
	},
	{
		ID: "spark-x26", Name: "Spark-X2.6",
		Role:        "Local assistant (1.7B class, GGUF Q4_K_M)",
		Identity:    "Spark — designed and developed by Shiboshree Roy",
		System:      sys("Spark", ""),
		Patterns:    []string{"spark-x", "spark_x", "spark"},
		OllamaNames: []string{"spark", "spark-x2.6"},
		StatusNote:  "Copy the Spark GGUF into models\\ or pull it in Ollama, then it appears Ready.",
		Expected:    "spark-*.gguf",
		Ctx:         4096, Temp: 0.7,
	},
	{
		ID: "bytemini", Name: "ByteMini",
		Role:        "Tiny from-scratch model (identity trained)",
		Identity:    "ByteMini — designed and developed by Shiboshree Roy",
		System:      sys("ByteMini", "Keep answers very short."),
		Patterns:    []string{"bytemini", "byte-mini", "byte_mini"},
		OllamaNames: []string{"bytemini"},
		StatusNote:  "Needs a GGUF export to run here. Generation quality was still weak at last test — retrain before real use.",
		Expected:    "bytemini*.gguf",
		Ctx:         2048, Temp: 0.7,
	},
	{
		ID: "qodora-power-ai", Name: "Qodora Power AI",
		Role:        "From-scratch transformer + agents experiment",
		Identity:    "Qodora Power AI — designed and developed by Shiboshree Roy",
		System:      sys("Qodora Power AI", ""),
		Patterns:    []string{"qodora-power", "power-ai", "power_ai"},
		OllamaNames: []string{"qodora-power-ai"},
		StatusNote:  "Needs a GGUF export. Math failed at last test (25+17) — do not trust it for calculation yet.",
		Expected:    "qodora-power*.gguf",
		Ctx:         2048, Temp: 0.6,
	},
	{
		ID: "saftbreaker", Name: "SaftBreaker (defensive)",
		Role:     "Defensive safety classifier — not a chat model, not a jailbreak tool",
		Identity: "SaftBreaker — designed and developed by Shiboshree Roy",
		System: sys("SaftBreaker",
			"You classify and explain unsafe requests and suggest safe alternatives. You never produce jailbreaks."),
		Patterns:    []string{"saftbreaker", "saft-breaker", "saft_breaker"},
		OllamaNames: []string{"saftbreaker"},
		StatusNote:  "Classifier build (~80% at last test). Only runs here if exported as a chat GGUF.",
		Expected:    "saftbreaker*.gguf",
		Ctx:         2048, Temp: 0.3,
	},
	{
		ID: "mygpt", Name: "MyGPT",
		Role:        "From-scratch GPT research model",
		Identity:    "MyGPT — designed and developed by Shiboshree Roy",
		System:      sys("MyGPT", ""),
		Patterns:    []string{"mygpt", "my-gpt"},
		OllamaNames: []string{"mygpt"},
		StatusNote:  "Needs a GGUF export to run here.",
		Expected:    "mygpt*.gguf",
		Ctx:         2048, Temp: 0.7,
	},
	{
		ID: "nova-agi", Name: "Nova-AGI",
		Role:        "Experimental AGI project model",
		Identity:    "Nova-AGI — designed and developed by Shiboshree Roy",
		System:      sys("Nova-AGI", ""),
		Patterns:    []string{"nova-agi", "nova_agi", "qodora-nova"},
		OllamaNames: []string{"nova-agi"},
		StatusNote:  "Kaggle run was cancelled earlier. Drop a GGUF into models\\ when a trained export exists.",
		Expected:    "nova-agi*.gguf",
		Ctx:         4096, Temp: 0.7,
	},
	{
		ID: "mariana-rustmini", Name: "Mariana RustMini",
		Role:        "Tiny Rust experiment model",
		Identity:    "Mariana RustMini — designed and developed by Shiboshree Roy",
		System:      sys("Mariana RustMini", "Keep answers very short."),
		Patterns:    []string{"rustmini", "rust-mini"},
		OllamaNames: []string{"rustmini"},
		StatusNote:  "Needs a GGUF export. Output was partly garbled at last test.",
		Expected:    "rustmini*.gguf",
		Ctx:         1024, Temp: 0.7,
	},
}

func catalogByID(id string) *CatalogEntry {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i]
		}
	}
	return nil
}

// matchCatalog returns the catalog entry a GGUF filename belongs to, or nil
// for a custom/unknown model. Order matters: specific versions first.
func matchCatalog(filename string) *CatalogEntry {
	f := strings.ToLower(filename)
	for i := range catalog {
		for _, p := range catalog[i].Patterns {
			if strings.Contains(f, p) {
				return &catalog[i]
			}
		}
	}
	return nil
}

func matchOllamaName(name string) *CatalogEntry {
	n := strings.ToLower(strings.Split(name, ":")[0])
	for i := range catalog {
		for _, o := range catalog[i].OllamaNames {
			if n == o {
				return &catalog[i]
			}
		}
	}
	return nil
}
