// Mock-Provider für die E2E-Tests: ein OpenAI-kompatibles Backend, das
// /v1/models listet und /v1/chat/completions als SSE mit fake-Tokens
// streamt. Jede Anfrage wird als JSON-Zeile nach MOCK_LOG geschrieben.
//
// Start:  node e2e/mock-provider.mjs            (lauscht auf :8099)
// Test:   $env:AIUI_BASE_URL="http://127.0.0.1:8099/v1"; .\bin\aiui.exe
import http from "node:http";
import fs from "node:fs";

const PORT = Number(process.env.MOCK_PORT ?? 8099);
const LOG = process.env.MOCK_LOG ?? "/tmp/mock-requests.log";
const MODEL = "mock-model";
// Bewusst als Markdown (inkl. Code-Block), damit der E2E-Test Fett- und
// Code-Block-Rendering prüfen kann.
const CHUNKS = [
  "Hallo",
  ", ",
  '**Welt!**\n\n```js\nconsole.log("Hallo, Welt!");\n```',
];

const server = http.createServer((req, res) => {
  if (req.method === "GET" && req.url === "/v1/models") {
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ object: "list", data: [{ id: MODEL, object: "model" }] }));
    return;
  }

  if (req.method === "POST" && req.url === "/v1/chat/completions") {
    let body = "";
    req.on("data", (c) => (body += c));
    req.on("end", () => {
      try {
        fs.appendFileSync(LOG, JSON.stringify(JSON.parse(body)) + "\n");
      } catch {
        // Logging darf den Test nicht stoppen
      }
      res.writeHead(200, {
        "Content-Type": "text/event-stream",
        "Cache-Control": "no-cache",
        Connection: "keep-alive",
      });
      for (const content of CHUNKS) {
        res.write(
          `data: ${JSON.stringify({
            id: "chatcmpl-mock",
            object: "chat.completion.chunk",
            model: MODEL,
            choices: [{ index: 0, delta: { content }, finish_reason: null }],
          })}\n\n`,
        );
      }
      res.write(
        `data: ${JSON.stringify({
          id: "chatcmpl-mock",
          object: "chat.completion.chunk",
          model: MODEL,
          choices: [{ index: 0, delta: {}, finish_reason: "stop" }],
        })}\n\n`,
      );
      res.write("data: [DONE]\n\n");
      res.end();
    });
    return;
  }

  if (req.method === "POST" && req.url === "/v1/embeddings") {
    let body = "";
    req.on("data", (c) => (body += c));
    req.on("end", () => {
      let parsed = {};
      try {
        parsed = JSON.parse(body);
      } catch {
        // ignorieren
      }
      const inputs = parsed.input ?? [];
      // Deterministische Vektoren (Bag-of-Runes, Dim 64), damit die Cosine-
      // Similarity offline testbar ist: gleiche Wörter => hohe Ähnlichkeit.
      const data = inputs.map((text, index) => {
        const vec = new Array(64).fill(0);
        for (const ch of String(text).toLowerCase()) {
          vec[ch.codePointAt(0) % 64] += 1;
        }
        const norm = Math.hypot(...vec) || 1;
        return { object: "embedding", index, embedding: vec.map((v) => v / norm) };
      });
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ object: "list", data, model: parsed.model ?? MODEL }));
    });
    return;
  }

  // Minimaler SearxNG-Endpunkt für die Websuche-Verifikation.
  if (req.method === "GET" && req.url.startsWith("/searxng/search")) {
    try {
      fs.appendFileSync(LOG, JSON.stringify({ searxng: req.url }) + "\n");
    } catch {
      // Logging darf den Test nicht stoppen
    }
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(
      JSON.stringify({
        results: [
          {
            title: "Mock-Treffer",
            url: "https://example.org/mock",
            content: "Inhalt des Mock-Treffers.",
          },
        ],
      }),
    );
    return;
  }

  // Minimaler Audio-Endpunkt für die TTS-Verifikation (loggt und liefert Fake-WAV).
  if (req.method === "POST" && req.url === "/v1/audio/speech") {
    let body = "";
    req.on("data", (c) => (body += c));
    req.on("end", () => {
      let parsed = {};
      try {
        parsed = JSON.parse(body);
      } catch {
        // ignorieren
      }
      try {
        fs.appendFileSync(LOG, JSON.stringify({ tts: { model: parsed.model, input: parsed.input } }) + "\n");
      } catch {
        // Logging darf den Test nicht stoppen
      }
      res.writeHead(200, { "Content-Type": "audio/wav" });
      res.end("RIFFMockAudioWav");
    });
    return;
  }

  // Minimaler Audio-Endpunkt für die STT-Verifikation.
  if (req.method === "POST" && req.url === "/v1/audio/transcriptions") {
    let body = "";
    req.on("data", (c) => (body += c));
    req.on("end", () => {
      try {
        fs.appendFileSync(LOG, JSON.stringify({ stt: true, size: body.length }) + "\n");
      } catch {
        // Logging darf den Test nicht stoppen
      }
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ text: "Mock-Transkript" }));
    });
    return;
  }

  res.writeHead(404, { "Content-Type": "application/json" });
  res.end(JSON.stringify({ error: "not found" }));
});

server.listen(PORT, "127.0.0.1", () => {
  console.log(`Mock-Provider läuft auf http://127.0.0.1:${PORT}/v1 (Log: ${LOG})`);
});