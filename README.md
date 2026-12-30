# Qodora AI — Offline Model Studio

![Qodora AI logo](assets/logo.png)

**Version 1.0.0** · **Designed and Developed by Shiboshree Roy**
Qodora Software Solution Service · Bangladesh

## What is Qodora AI?

Qodora AI is one offline Windows software to run **all of Shiboshree Roy's AI
models** on your own PC — no internet, no cloud, no account. Your chats and
model files never leave this PC: the app only talks to `127.0.0.1`.

Catalogued models (13): Mariana_Snailfish, Raksha-AGI v1.0, Bongo-AGI v2.0,
Bongo-AGI v1.0, Dark_GPT v1.0, NetSathi, Spark-X2.6, ByteMini,
Qodora Power AI, SaftBreaker (defensive), MyGPT, Nova-AGI, Mariana RustMini —
plus **any other GGUF model** you add, and any model already in Ollama.

## What it can do

- **Streaming offline chat** in English, Bangla and Banglish, with each
  model's own identity system prompt.
- **Two engines:** bundled llama.cpp (`engines\llama-server.exe`, runs a
  `.gguf` directly — nothing else to install) and Ollama. Auto mode picks
  the best available.
- **Upload GGUF inside the software:** Upload button or drag-and-drop with
  progress bar and GGUF header check; saved into `models\`, READY automatically.
- **Model manager:** auto-scans `models\` (and folders you add), shows
  READY / WAITING, file size, and the exact file each waiting model needs.
- **Register to Ollama** in one click (identity Modelfile saved to
  `data\modelfiles\`).
- **Identity Test:** asks “Who are you?”, verifies
  “<Model> — designed and developed by Shiboshree Roy”, reports tokens/second.
- **Controls:** temperature, context size, Start/Stop engine (free RAM).
- **Local API** for your Laravel / school / ERP apps, OpenAI-compatible:
  `POST http://127.0.0.1:8765/v1/chat/completions`,
  `GET http://127.0.0.1:8765/v1/models` (model id = card id, e.g. `raksha-agi-v1`).
- **About page** inside the app (ⓘ About button) and `GET /api/about`.
- **Chat history** saved only on this PC (`data\history.json`).

## How to use

1. Unzip anywhere, e.g. `D:\QodoraAI`. Keep `QodoraAI.exe`, `models\` and
   `engines\` together.
2. **Upload your model `.gguf` file inside Qodora AI** (left panel: Upload
   GGUF button or drag-and-drop), or copy it into `models\`, for example:
   - `raksha-agi-v1.0-q4_k_m.gguf`
   - `bongo-agi-v1*.gguf` / `bongo-agi-v2*.gguf`
   - `dark-gpt-q4_k_m.gguf`
   - `mariana-snailfish-*.gguf` (after v12 training export)
   - any other `.gguf` — it appears as a custom model.

   **Model weights are not inside this zip.** They are your private files
   (several GB each, private Hugging Face). This software runs them; it does
   not contain them.
3. Double-click **QodoraAI.exe**. Keep its black window open; the browser
   opens `http://127.0.0.1:8765` automatically.
4. Green **READY** = model is on this PC. Click it and chat. The first
   answer loads the model into RAM, so it is slower; then it streams.
5. After copying new files, press **Rescan models**. Add other folders
   (e.g. `D:\Models`) from the left panel.
6. Stop with Ctrl+C in the Qodora AI window. **Stop Engine** frees RAM first.

Optional flags: `QodoraAI.exe -port 8766`, `-no-browser`,
`-ollama http://127.0.0.1:11434`, `-models D:\Models`.

## Requirements

Windows 10/11 64-bit. Built for Intel Core i5 + 16 GB RAM, no GPU (CPU
inference): 1.5B–3B Q4 models run comfortably, 4B–8B Q4 work slower.
Keep model size + ~2 GB free RAM. No Python/Node/internet needed.

## Honest limits

- Only **GGUF** chat models run directly. Safetensors/adapter folders must
  first be merged + converted to GGUF (your Colab/Kaggle export step).
- A model still training becomes READY only after its GGUF is copied in.
- CPU speed is real but not cloud speed.
- Bongo-AGI base licence: Qwen Research (non-commercial) — do not sell it.
- Defensive models (Mariana_Snailfish, Raksha-AGI, SaftBreaker) refuse
  malware / phishing / jailbreak help by design.
- Old NetSathi micro smoke GGUF is degenerate — only use a retrained export.
- Qodora Power AI math failed its last test — do not trust it for calculation.

## Troubleshooting

- **WAITING:** `.gguf` not in a scanned folder — check expected filename on
  the card, copy it in, Rescan.
- **Engine failed:** usually not enough free RAM, or `engines\` was moved.
  See `data\llama-server.log`.
- **Ollama not running:** fine — bundled engine runs GGUF directly.
- **Port busy:** another copy is open, or use `-port 8766`.
- **Browser did not open:** open `http://127.0.0.1:8765` manually.

## Credits & licence

Qodora AI software, logo and catalogued models: **Shiboshree Roy /
Qodora Software Solution Service**. Bundled inference engine: llama.cpp
(MIT, ggml-org, build b13842 win-cpu-x64). Ollama is a separate optional
app by its own authors. Each model keeps its own base-model licence.

## Download

Get **QodoraAI-Setup-v1.0.0.exe** (Inno Setup installer) or
**QodoraAI-v1.0.0.zip** (portable) from the
[Releases](https://github.com/shiboshreeroydev/qodora-ai/releases) page.
Verify downloads with `SHA256SUMS.txt` in the release.

## Rebuild from source

Go, standard library only. On Windows with Go installed, run
`build_exe.bat` in this folder to build `QodoraAI.exe`.
The Inno Setup installer script is `installer/QodoraAI.iss`
(compile with Inno Setup 7 ISCC; payload folder layout is documented
in the script header). Tests: `go test ./...`
