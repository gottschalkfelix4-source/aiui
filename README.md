# ⚡ aiui

Schlankes, selbst gehostetes Chat-UI — eine schnelle Alternative zu Open Web UI.

**Warum noch eine?** Open Web UI fühlt sich vor allem bei kleinen/lokalen Modellen träge an
(Polling-Architektur, schweres Frontend, viel Roundtrip). aiui setzt auf das Gegenteil:

- **Ein SSE-Stream pro Antwort** — Tokens werden chunkweise von Go direkt an den Browser geflusht. Kein Polling, kein Buffering.
- **Optimistisches UI** — Nachrichten erscheinen sofort; Stream-Deltas werden pro Frame gebündelt (max. 60 Renders/s).
- **Eine kleine Go-Binary** bettet das ganze Frontend ein → ein Prozess, ein Container, ~50 MB RAM idle.
- **Assistant-Prefill** — Prefill-Suffix wird als letzter `assistant`-Turn an die API gereicht (ChatML-kompatibel), die gespeicherte Antwort enthält Präfix + Fortsetzung.
- **Editing & Varianten** — Nachrichten editieren, neu generieren, Varianten wechseln (alles ohne Roundtrip-Verzögerung, alte Versionen bleiben erhalten).
- **Wissensbasen (RAG)** — Textdateien in Wissensbasen hochladen und einbetten lassen; pro Chat als Kontext zuschaltbar (die Top-3-Treffer gehen als System-Kontext in die Antwort ein).
- **Gedächtnis** — Fakten über den Nutzer pflegen, die jeder Antwort als System-Kontext beigegeben werden.
- **Websuche (SearxNG)** — optionale SearxNG-Anbindung, pro Chat zuschaltbar; Treffer werden mit Quellenangabe in den Kontext injiziert.
- **Sprache** — Vorlesen von Antworten und Diktat im Eingabefeld über die Audio-Endpunkte des Providers (`/v1/audio/speech`, `/v1/audio/transcriptions`).

Die Funktions-Orientierung ist Open Web UI — Parität ohne deren Store-Erweiterungen:
Chat-Verwaltung mit Pinning, Archiv und Volltextsuche, Prompt-Bibliothek, temporäre Chats,
Markdown-Export, Selbst-Registrierung, Gruppen mit Modell-Freischalten, eigene und umbenannte
Modelleinträge sowie ein vollständiges Admin-Panel.

## Provider

aiui spricht **eine** API: OpenAI-kompatible `/v1/chat/completions`, `/v1/models`,
`/v1/embeddings` (für Wissensbasen) und optional `/v1/audio/speech` +
`/v1/audio/transcriptions` (für Vorlesen und Diktat). Damit funktionieren
Ollama, vLLM, LM Studio, llama.cpp, OpenRouter, Groq, Together, … — alles mit einer Base-URL anbindbar.

## Schnellstart (lokal)

Voraussetzungen: Go ≥ 1.27, Node ≥ 22 mit pnpm.

```bash
# Entwicklung: Backend (:8080) und Vite-Dev-Server (:5173, proxyt /api)
make dev-backend   # Terminal 1
make dev-web       # Terminal 2

# Produktions-Build (Frontend → Go-Embed → bin/aiui)
make build
AIUI_BASE_URL=http://localhost:11434/v1 ./bin/aiui
# → http://localhost:8080
```

## Konfiguration (Umgebungsvariablen)

| Variable | Default | Bedeutung |
|---|---|---|
| `PORT` | `8080` | Listen-Port |
| `AIUI_DATA_DIR` | `data` | Verzeichnis für SQLite (`aiui.db`) |
| `AIUI_BASE_URL` | – | Base-URL des einzelnen Providers, z. B. `http://localhost:11434/v1` |
| `AIUI_API_KEY` | – | API-Key zum Provider (Bearer Token) |
| `AIUI_PROVIDERS` | – | JSON-Array mehrerer Provider (siehe unten); hat Vorrang vor `AIUI_BASE_URL` |
| `AIUI_PASSWORD` | – (offen) | Bootstrap-Passwort: legt beim ersten Start den Admin `admin` an, solange noch keine User existieren; ohne Setzen und ohne User ist die Instanz offen (nur LAN!) |

Mehrere Provider:

```bash
AIUI_PROVIDERS='[
  {"id":"ollama","name":"Ollama","baseURL":"http://host.docker.internal:11434/v1"},
  {"id":"openrouter","name":"OpenRouter","baseURL":"https://openrouter.ai/api/v1","apiKey":"sk-or-..."}
]'
```

## Authentifizierung & Admin-Panel

aiui verwaltet Benutzer selbst in SQLite — ohne externen Identity-Provider:

- **Offener Modus:** existiert kein User und ist `AIUI_PASSWORD` nicht gesetzt, gibt es keinen Login
  (nur fürs LAN/Docker-Netz nutzen).
- **Bootstrap:** ist `AIUI_PASSWORD` gesetzt und existiert noch kein User, wird beim ersten Start
  der Admin `admin` angelegt.
- **Sessions:** 30-Tage-Cookie (`aiui_session`, HttpOnly, SameSite=Lax); Passwörter liegen als
  PBKDF2-HMAC-SHA256-Hashes in der Datenbank.
- **Admin-Panel** (Benutzermenü unten links → „Admin-Panel“): Benutzer anlegen/bearbeiten/löschen
  mit Rollen, Gruppen mit Mitglieder- und Modell-Freischalten (Platzhalter mit `*` am Ende),
  OpenAI-kompatible Anbieter verbinden und testen, eigene bzw. umbenannte Modelleinträge
  pflegen, Instanz-Name, Standard-Theme, Selbst-Registrierung, Embedding-Modell, SearxNG-URL
  sowie Sprach- und Transkriptionsmodelle setzen. Der letzte Admin kann sich weder selbst
  löschen noch die Rolle entziehen.

## Docker

```bash
docker build -t aiui:local .
docker run --rm -p 8080:8080 \
  -e AIUI_BASE_URL=http://host.docker.internal:11434/v1 \
  -v aiui-data:/data aiui:local
```

Oder mit Compose:

```bash
AIUI_BASE_URL=http://host.docker.internal:11434/v1 docker compose up -d
```

Images werden bei Push auf `main` automatisch nach GHCR gebaut:
`ghcr.io/gottschalkfelix4-source/aiui:latest` (linux/amd64).

**Hinweis Berechtigungen:** Der Container läuft als root. Auf Unraid (Bind-Mount nach
`/mnt/user/appdata/…`, meist root-owns) kann ein Unprivileged-User die SQLite-Datei sonst
nicht anlegen. Anzeichen: `store: schema: unable to open database file … (14)` beim
Containerstart → dann das Image aktualisieren oder dem Verzeichnis Schreibrechte geben.

## Unraid

**Einzeiler** (per SSH oder WebTerminal auf Unraid) — legt das Template in Unraids Template-Ordner:

```bash
wget -O /boot/config/plugins/dockerMan/templates-user/aiui.xml https://raw.githubusercontent.com/gottschalkfelix4-source/aiui/main/unraid-template.xml
```

Danach: **Docker → Add Container** → Template „aiui" wählen → **AIUI_BASE_URL** auf die
Provider-IP setzen (z. B. `http://192.168.1.10:11434/v1`) → Apply.

Ohne SSH: Die obige URL in die Suche von **Community Applications** einfügen — Unraid bietet dann
an, das Template zu laden.

Manuell statt Template:

1. **Docker → Add Container**:
   - Repository: `ghcr.io/gottschalkfelix4-source/aiui:latest`
   - Port: `8080`
   - Pfad: `/mnt/user/appdata/aiui` → Container-Pfad `/data`
   - Variable: `AIUI_BASE_URL` = `http://192.168.1.10:11434/v1` (IP des Ollama-Hosts)
   - optional `AIUI_PASSWORD`

Hinweis: Läuft der Provider auf dem Unraid-Host selbst, ist er aus dem Container meist über
die LAN-IP des Hosts (`http://192.168.1.x:11434/v1`) oder `http://172.17.0.1:11434/v1` (docker0) erreichbar.

## Entwicklung & Tests

```bash
make test        # Go-Tests + TypeScript-Check
cd web && pnpm e2e   # Playwright-E2E (braucht laufende Instanz + Mock-Provider)
```

Der E2E-Test erwartet eine aiui-Instanz auf `:8090` und einen Mock-Provider auf `:8099`
(`node web/e2e/mock-provider.mjs`, überschreibbar via `AIUI_E2E_BASE`/`AIUI_E2E_LOG`).

## Architektur

```
Browser (React-SPA) ⇄ Go-Server ⇄ OpenAI-kompatible API
                        │
                      SQLite (Chats, Nachrichten als Baum mit aktiven Pfaden)
```

- `cmd/aiui` — Einstiegspunkt
- `internal/server` — HTTP-Router, SSE-Completions, Auth, statisches Frontend (`go:embed`)
- `internal/provider` — OpenAI-kompatibler Client (Modelliste + Streaming)
- `internal/store` — SQLite-Persistenz; Nachrichten bilden einen Baum (`parent_id`),
  pro Chat existiert genau ein aktiver Pfad, Geschwister = Varianten; dazu User, Sessions,
  Anbieter, Einstellungen, Wissensbasen, Gedächtnis, Gruppen und eigene Modelle
- `internal/config` — Env-Konfiguration
- `web/` — React 19 + Vite + Tailwind (marked/DOMPurify/highlight.js), wird per `make build` eingebettet