# Qodora AI — Offline Model Studio (বাংলা গাইড)

**Version 1.0.0** · **Designed and Developed by Shiboshree Roy**
Qodora Software Solution Service · Bangladesh

## Qodora AI কী?

Qodora AI হলো একটি offline Windows software, যেটা দিয়ে তোমার **সব AI model**
নিজের PC-তেই চালাতে পারবে — internet লাগবে না, cloud লাগবে না, account লাগবে না।
Chat আর model file PC-র বাইরে যাবে না (app শুধু `127.0.0.1`-এ কথা বলে)।

Model list (13টি): Mariana_Snailfish, Raksha-AGI v1.0, Bongo-AGI v2.0,
Bongo-AGI v1.0, Dark_GPT v1.0, NetSathi, Spark-X2.6, ByteMini,
Qodora Power AI, SaftBreaker (defensive), MyGPT, Nova-AGI, Mariana RustMini —
আর তুমি চাইলে যেকোনো অন্য `.gguf` model-ও যোগ করতে পারবে।

## কী কী করতে পারে?

- **Offline streaming chat** — English, বাংলা, Banglish; প্রতিটা model-এর নিজের identity prompt সহ।
- **দুইটা engine:** bundled llama.cpp (`.gguf` সরাসরি চলে, আলাদা কিছু install লাগবে না) আর Ollama। Auto mode নিজেই best-টা বেছে নেয়।
- **Software-এর ভিতরেই GGUF upload:** Upload button বা drag-and-drop, progress bar + GGUF header check সহ; `models\`-এ save হয়ে READY হয়ে যায়।
- **Model manager:** `models\` folder auto-scan করে, READY / WAITING, file size আর কোন file লাগবে তা দেখায়।
- **Register to Ollama** এক click-এ (Modelfile `data\modelfiles\`-এ save হয়)।
- **Identity Test:** “Who are you?” জিজ্ঞেস করে যাচাই করে model ঠিক নাম + “designed and developed by Shiboshree Roy” বলছে কিনা, speed (tokens/second) সহ।
- **Local API:** তোমার Laravel / school / ERP software থেকে offline model ব্যবহারের জন্য —
  `POST http://127.0.0.1:8765/v1/chat/completions`
- **About page:** app-এর ভিতরে ⓘ About button-এ সব তথ্য।
- **Chat history:** শুধু এই PC-তে (`data\history.json`)।

## কীভাবে ব্যবহার করবে?

1. Zip-টা যেকোনো জায়গায় unzip করো, যেমন `D:\QodoraAI`। `QodoraAI.exe`, `models\`, `engines\` একসাথে রাখো।
2. **Qodora AI-এর ভিতরেই `.gguf` file upload করো** (বাম panel: Upload GGUF button বা drag-and-drop), অথবা `models\` folder-এ copy করো, যেমন:
   `raksha-agi-v1.0-q4_k_m.gguf`, `bongo-agi-v1*.gguf`, `dark-gpt-q4_k_m.gguf`,
   training শেষ হলে `mariana-snailfish-*.gguf`।
   **মনে রেখো: model weights এই zip-এর ভিতরে নেই** — ওগুলো তোমার private file
   (প্রতিটা কয়েক GB, private Hugging Face-এ আছে)। এই software ওগুলো চালায়।
3. **QodoraAI.exe** double-click করো। কালো window-টা খোলা রাখো; browser-এ
   `http://127.0.0.1:8765` নিজে নিজে খুলবে।
4. সবুজ **READY** মানে model PC-তে আছে। Click করে chat শুরু করো।
   প্রথম answer-এ model RAM-এ load হয় বলে একটু slow হবে, তারপর streaming চলবে।
5. নতুন file copy করার পর **Rescan models** চাপ দাও।
6. বন্ধ করতে Qodora AI window-তে Ctrl+C। RAM খালি করতে আগে **Stop Engine**।

## PC requirement

Windows 10/11 64-bit। তোমার PC (i5, 16 GB RAM, GPU নেই) অনুযায়ী বানানো:
1.5B–3B Q4 model আরামে চলবে, 4B–8B Q4 চলবে তবে slow। Python/Node/internet লাগবে না।

## সত্যি limit গুলো

- শুধু **GGUF** chat model সরাসরি চলে। Safetensors/adapter আগে merge + GGUF convert করতে হবে।
- যেই model এখনো training-এ আছে, তার GGUF copy না করা পর্যন্ত READY হবে না।
- CPU speed cloud-এর মতো হবে না — এটা real, honest speed।
- Bongo-AGI base licence Qwen Research (non-commercial) — বিক্রি করা যাবে না।
- Defensive model গুলো (Mariana, Raksha, SaftBreaker) malware/phishing/jailbreak-এ সাহায্য করবে না — এটাই design।

## সমস্যা হলে

- **WAITING দেখালে:** `.gguf` file scanned folder-এ নেই — card-এ expected filename দেখে copy করে Rescan দাও।
- **Engine start fail:** সাধারণত free RAM কম, অথবা `engines\` folder সরানো হয়েছে। `data\llama-server.log` দেখো।
- **Ollama চলছে না:** সমস্যা নেই — bundled engine দিয়েই GGUF চলবে।
- **Browser খুললো না:** নিজে `http://127.0.0.1:8765` খোলো।
