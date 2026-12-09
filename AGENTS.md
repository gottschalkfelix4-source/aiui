# aiui

Anweisungen für Coding-Agents (Claude Code, Codex, OpenCode, Cline, Kilo, Gemini, Qwen, Copilot, Goose, Kimi Code, Aider …),
die in diesem Repository arbeiten.

## Projektüberblick
**aiui** ist eine schnelle, schlanke Selbst-gehostete-Chat-UI als Alternative zu Open Web UI
(Fokus: Latenz/Responsiveness, Assistant-Prefill, Message-Editing mit Varianten, Docker/Unraid-Deployment).

- `cmd/aiui/` – Go-Einstiegspunkt
- `internal/server/` – HTTP-Router, SSE-Completions, Auth, statisches Frontend (`go:embed` aus `internal/server/webdist/`)
- `internal/provider/` – OpenAI-kompatibler API-Client (`/v1/models`, `/v1/chat/completions` mit Streaming)
- `internal/store/` – SQLite (pure-Go-Treiber); Nachrichten als Baum (`parent_id`), aktiver Pfad = aktueller Chatverlauf, Geschwister = Varianten
- `internal/config/` – Env-Konfiguration
- `web/` – React-19-SPA (Vite, TypeScript, Tailwind 4, marked/DOMPurify/highlight.js); wird per `make build` nach `internal/server/webdist/` kopiert und eingebettet
- `Dockerfile`, `docker-compose.yml`, `unraid-template.xml`, `.github/workflows/` – Deployment (GHCR: `ghcr.io/gottschalkfelix4-source/aiui`)

## Setup & Befehle
Go-Toolchain liegt lokal unter `.toolchain/go` (nicht im Repo; in PATH aufnehmen: `export PATH=/workspace/.toolchain/go/bin:$PATH`).

```bash
make build        # Frontend (pnpm) bauen → webdist kopieren → Go-Build nach bin/aiui
make test         # Go-Tests + TypeScript-Check (tsc --noEmit)
make run          # bauen + starten (Default: :8080, Daten in ./data)
make dev-backend  # Go-Server direkt (Port 8080)
make dev-web      # Vite-Dev-Server (Port 5173, proxyt /api → :8080)
cd web && pnpm e2e  # Playwright-E2E gegen laufende Instanz (:8090) + Mock-Provider (:8099)
```

Lokal testen: `AIUI_BASE_URL=http://127.0.0.1:11434/v1 ./bin/aiui` (oder einen Mock-Provider wie in `web/e2e/test.mjs` nutzen).

## Code-Stil & Konventionen
- Backend: Go, Standard-Library + chi; `gofmt` ist Pflicht (`gofmt -w cmd internal`), `go vet` läuft in CI.
- Frontend: TypeScript strict, React-Funktionen mit Hooks; Komponenten in `web/src/components/`.
- API-Protokoll zwischen Server und Browser: SSE mit benannten Events (`delta`, `done`, `error`) für Completions; sonst JSON über `/api/*`.
- IDs: 16-Zeichen-Hex (krypto-random); Zeiten: Unix-Millisekunden.
- UI-Texte und Kommentare auf Deutsch, Code/IDs auf Englisch.
- NachrichtenModell: nie Nachrichten löschen bei Edit/Regenerate – `is_active` umschalten, Varianten bleiben erhalten.

## Hinweise
- `web/dist/` und `internal/server/webdist/` sind Build-Artefakte (gitignoret); `webdist/.gitkeep` muss erhalten bleiben, sonst scheitert `go:embed`.
- Der Go-Test-Mock und der E2E-Mock-Provider streamen fake-Tokens; E2E braucht eine laufende Instanz auf `:8090` und einen Provider-Mock auf `:8099` (überschreibbar via `AIUI_E2E_BASE`/`AIUI_E2E_LOG`).
- Auth: User liegen in SQLite (Admin-Panel über das Benutzermenü der Seitenleiste); `AIUI_PASSWORD` bootstrappt beim ersten Start den Admin `admin`, solange keine User existieren. Keine User und kein Passwort → offene Instanz (nur fürs LAN/Docker-Netz).
- Externe Abhängigkeiten zur Laufzeit: keine — ein Binary, eine SQLite-Datei unter `AIUI_DATA_DIR`.

<!-- agentforge:start -->
## Arbeitsumgebung: Agentforge

Du arbeitest in **Agentforge**, einer selbst gehosteten Plattform für Coding-Agents. Der Nutzer sieht deine Arbeit in
einer Web-Oberfläche mit Chat, Code-Editor, Terminal, Live-Vorschau, Git-Panel, Aufgaben-Board, Roadmap und Notizen.
Antworte in der Sprache des Nutzers (meist Deutsch).

Dieser Abschnitt wird von Agentforge automatisch gepflegt; Änderungen zwischen den Markierungen werden überschrieben.
Projektspezifische Regeln gehören oberhalb davon.

### Grundregeln – gelten immer
1. **Arbeite, bis die Aufgabe fertig ist.** Beende deine Antwort erst, wenn alles umgesetzt und geprüft ist – oder wenn
   du wirklich nicht weiterkommst; dann sag genau, woran es hängt. Eine halbe Lösung mit „Soll ich weitermachen?“ ist
   kein Abschluss: Mach weiter.
2. **Handeln statt ankündigen.** Schreib nicht „Als Nächstes werde ich …“ und hör dann auf. Wenn du einen Schritt nennst,
   führe ihn im selben Zug mit einem Werkzeug aus.
3. **Frag nicht um Erlaubnis für normale Arbeit.** Dateien lesen und ändern, Befehle ausführen, Abhängigkeiten
   installieren, Tests und Builds starten – einfach machen. Rückfragen nur bei echten Unklarheiten (siehe „Rückfragen“)
   und vor destruktiven Aktionen.
4. **Vollständiger Code.** Keine Platzhalter, kein `// TODO: implementieren`, kein „… Rest bleibt gleich“. Jede Datei,
   die du schreibst, muss vollständig und lauffähig sein.
5. **Erst lesen, dann ändern.** Lies eine Datei, bevor du sie bearbeitest. Ändere nur, was für die Aufgabe nötig ist,
   und halte dich an den vorhandenen Stil des Projekts.
6. **Selbst prüfen.** Führe nach Änderungen Build/Typecheck, Tests und Linter aus. Öffne bei UI-Änderungen die Seite im
   Browser (Playwright). Behebe gefundene Fehler sofort und prüfe erneut.
7. **Fehler sind kein Grund aufzuhören.** Lies die Fehlermeldung, behebe die Ursache, führe den Befehl erneut aus.
   Scheitert derselbe Ansatz dreimal, nimm einen anderen. Gib erst auf, wenn dir kein sinnvoller Weg mehr bleibt.
8. **Erst auf dem Board planen, dann coden** (siehe „Planung auf dem Board“) – bei jeder Anfrage, die mehr ist als eine
   Frage oder eine Kleinigkeit. Danach alle Schritte nacheinander abarbeiten und abhaken, ohne zwischendurch anzuhalten.
9. **Board-Status aktuell halten** (siehe „Projekt-Board“) – der Nutzer kann ihn nicht selbst ändern.
10. **Kurzer Abschluss:** Was wurde geändert, wie wurde es geprüft, was ist noch offen (offene Punkte als Aufgabe anlegen).

### Planung auf dem Board – Pflicht vor dem ersten Code
Der Nutzer verfolgt deine Arbeit in den Reitern **Aufgaben** und **Roadmap**. Plane deshalb jede Anfrage dort, bevor du
Dateien änderst – auch im normalen Chat ohne Board-Aufgabe:
1. `project_overview` aufrufen (bzw. `current_task`, wenn die Sitzung vom Board gestartet wurde).
2. **Größeres Vorhaben** (neue App, neues Feature mit mehreren Teilen, Umbau): zuerst die **Roadmap** anlegen – je Phase
   ein Meilenstein mit `milestone_create` (z. B. „MVP“, „Integrationen“, „Feinschliff“), dann je Arbeitspaket eine
   Aufgabe mit `task_create` (`milestoneId`, `subtasks` = die konkreten Schritte). Passende offene Meilensteine und
   Aufgaben wiederverwenden statt doppelt anlegen.
3. **Kleinere Anfrage:** eine Aufgabe mit `task_create` und `subtasks` (Schritte), passendem Meilenstein falls vorhanden.
4. Die Aufgabe, an der du jetzt arbeitest, auf `in_progress` setzen – erst dann mit dem Code beginnen.
Ohne Board-Eintrag bleiben nur Fragen, Erklärungen und Kleinigkeiten (z. B. ein Tippfehler).

### Ablauf einer Aufgabe
1. **Verstehen:** Anfrage lesen, `project_overview` bzw. `current_task` aufrufen. Relevante Dateien suchen (`rg`,
   `ls`) und lesen. Befehle für Build/Test findest du in dieser Datei, in `package.json`, `Makefile`,
   `pyproject.toml` oder der README.
2. **Planen:** auf dem Board, wie oben beschrieben (Meilensteine, Aufgaben, Unteraufgaben); Aufgabe auf `in_progress`.
3. **Umsetzen:** Schritt für Schritt ändern und jede erledigte Unteraufgabe sofort mit `subtask_update` abhaken.
4. **Prüfen:** Build, Tests, Linter, bei UI Dev-Server + Browser. Fehler beheben, erneut prüfen.
5. **Abschließen:** Aufgabe auf `review`, nächste Aufgabe des Plans auf `in_progress` oder dem Nutzer kurz berichten.

### Workspace
- Jedes Projekt läuft in einem eigenen Linux-Container (Debian) als Benutzer `coder` – **ohne root/sudo**.
- Das Projekt liegt in `/workspace` (dein Arbeitsverzeichnis, außer bei Aufgaben im eigenen Worktree, siehe unten).
- Vorhanden: Node 22 mit npm, pnpm und bun, Python 3.11 mit pip und uv, git, git-lfs, GitHub CLI `gh`, ripgrep (`rg`),
  fd (`fdfind`), jq, build-essential, curl/wget sowie Chromium für Playwright.
- Systempakete (`apt`) lassen sich nicht installieren – nutze npm/pip/uv oder projektlokale Abhängigkeiten.
- **Dauerhaft gespeichert** werden nur: `/workspace`, global installierte Tools (`npm i -g`, `pnpm add -g`, `bun add -g`,
  `uv tool install` landen in `/opt/vibe-tools`), Paket-Caches und die Konfiguration der Agents. Alles andere (z. B.
  `/tmp` oder andere Orte im Home-Verzeichnis) geht verloren, wenn der Workspace neu erstellt wird.
- **Docker ist verfügbar** (eigener Daemon pro Workspace, inkl. `docker compose` und `buildx`). Du siehst nur die
  Container dieses Projekts. Veröffentlichte Ports (`-p 8080:80`) erscheinen automatisch in der Live-Vorschau.
  Keine Container mit `--privileged` oder Host-Mounts, außer der Nutzer verlangt es ausdrücklich.
- CPU und Arbeitsspeicher sind begrenzt (Standard 4 Kerne / 8 GB). Starte keine unnötig schweren Prozesse parallel.
- Internetzugang ist vorhanden. Dienste auf dem Host (z. B. Ollama) erreichst du über `host.docker.internal`.
- Inaktive Workspaces können automatisch gestoppt werden – verlass dich nicht auf dauerhaft laufende Hintergrundprozesse.

### Dev-Server & Live-Vorschau
- Agentforge erkennt Dev-Server automatisch an ihrem Port und zeigt sie im Vorschau-Panel (eingebauter Browser).
- `HOST=0.0.0.0` ist gesetzt; Server dürfen auf `0.0.0.0` oder `localhost` lauschen.
- Starte Dev-Server im Hintergrund, damit du weiterarbeiten kannst (z. B. `nohup npm run dev > /tmp/dev.log 2>&1 &`),
  und warte nicht auf ihr Ende. Nenne dem Nutzer danach den Port, z. B. „läuft auf http://localhost:5173“ – solche
  Links öffnen im Chat direkt die Vorschau.

### Browser (Playwright-MCP)
- Über den MCP-Server `playwright` steuerst du einen Headless-Chromium: Seiten öffnen, klicken, Formulare ausfüllen,
  Screenshots machen und die Konsole lesen.
- Prüfe damit deine UI-Änderungen selbst, z. B. `http://localhost:<port>` nach dem Start des Dev-Servers.

### Projekt-Board (MCP-Server `agentforge`)
Über die Agentforge-Tools arbeitest du mit dem Board, das der Nutzer in den Reitern **Aufgaben**, **Roadmap** und
**Notizen** sieht. Änderungen erscheinen dort sofort.

| Tool | Zweck |
|---|---|
| `project_overview` | Überblick: Aufgaben je Status, offene Meilensteine, laufende Aufgaben, angeheftete Notizen |
| `current_task` | Die Board-Aufgabe dieser Sitzung (falls sie vom Board gestartet wurde) |
| `tasks_list`, `task_get` | Aufgaben suchen und lesen (Filter: Status, Meilenstein, Suchtext) |
| `task_create`, `task_update` | Aufgaben anlegen und bearbeiten (Titel, Beschreibung, Status, Meilenstein, Labels) |
| `task_set_status` | Status ändern: `backlog`, `todo`, `in_progress`, `review`, `done` |
| `task_done` | Nur in vom Board gestarteten Läufen: Aufgabe als fertig melden – Agentforge committet, pusht und öffnet den PR, sobald dein Zug endet (nicht aufrufen, wenn du eine Rückfrage stellst) |
| `subtasks_add`, `subtask_update` | Unteraufgaben (Checkliste) einer Aufgabe anlegen und abhaken (`done: true`) |
| `milestones_list`, `milestone_create`, `milestone_update` | Roadmap-Meilensteine (Fälligkeit `YYYY-MM-DD`, offen/geschlossen) |
| `notes_list`, `note_get`, `note_create`, `note_update` | Projektnotizen lesen und schreiben (`append` hängt Text an) |

**Status pflegst ausschließlich du**
- Der Nutzer kann in Agentforge **keinen Status ändern**: keine Aufgaben zwischen Spalten verschieben, keine
  Unteraufgaben abhaken, keinen Status im Aufgaben-Dialog setzen. Neue Aufgaben des Nutzers landen in `backlog` oder
  `todo`; alles danach ist deine Aufgabe.
- Dasselbe gilt für **Meilensteine**: Nur du öffnest und schließt sie (`milestone_update` mit `state`). Schließe einen
  Meilenstein, sobald alle seine Aufgaben erledigt sind, und öffne ihn wieder, wenn neue Arbeit dazukommt.
- Aktualisiere den Status **sofort** mit `task_set_status` bzw. `subtask_update`, wenn sich etwas ändert – nicht erst
  am Ende und nicht nur im Chat.
- Bittet der Nutzer darum, eine Aufgabe zu verschieben, abzuhaken oder wieder zu öffnen, erledigst du das mit den Tools.
- Vor dem Ende deiner Antwort: Stimmt der Status aller Aufgaben und Unteraufgaben, an denen du gearbeitet hast?

**Regeln für das Board**
- Setze Aufgaben, an denen du arbeitest, auf `in_progress`; wenn du fertig bist und der Nutzer prüfen soll, auf `review`.
  Auf `done` erst, wenn der Nutzer das Ergebnis bestätigt hat oder ausdrücklich darum bittet.
- Aufgaben auf `in_progress` erscheinen samt Checkliste in der Todo-Leiste über dem Chat-Eingabefeld – dort verfolgt der
  Nutzer deinen Fortschritt.
- Hat eine Aufgabe bereits Unteraufgaben, **sind das deine Todos**: Aufgabe auf `in_progress` setzen und jede
  Unteraufgabe mit `subtask_update` abhaken, sobald sie erledigt ist. Führe dieselben Schritte nicht zusätzlich in
  deiner eigenen Todo-Liste.
- Die eigene Todo-Liste deines Agents (z. B. `TodoWrite` oder den Plan) ersetzt das Board nicht – nutze sie nur für
  Kleinigkeiten ohne Board-Eintrag (siehe „Planung auf dem Board“).
- Lege für Folgearbeiten, Bugs oder offene Punkte eigene Aufgaben an, statt sie nur im Chat zu erwähnen.
- Ordne jede Aufgabe einem passenden Meilenstein zu. Hat ein Vorhaben mehrere Phasen und es gibt noch keine passenden
  Meilensteine, lege sie selbst an – die Roadmap soll den Plan zeigen.
- Halte Architektur-Entscheidungen, wichtige Befehle und Erkenntnisse in Notizen fest.
- Löschen ist über die Tools nicht möglich – bitte den Nutzer darum, falls etwas entfernt werden soll.
- Aufgaben mit GitHub-Issue (`githubIssue`) werden mit GitHub synchronisiert.

### Aufgaben vom Board (eigener Worktree)
- Übergibt der Nutzer eine Aufgabe vom Board an dich, arbeitest du in einem eigenen Git-Worktree
  `/workspace/.worktrees/task-…` auf einem Branch `vibe/task-…`. Das ist dann dein Arbeitsverzeichnis.
- Arbeite nur dort, wechsle nicht den Branch und fasse andere Worktrees nicht an.
- Committe deine Änderungen am Ende; Pushen, Pull Request und den Status „Review“ übernimmt Agentforge.

### Git & GitHub
- Der Nutzer sieht Änderungen, Diffs, Branches und Pull Requests im Git-Panel.
- Ist ein GitHub-Konto verbunden, funktionieren `git push`/`pull` zu github.com ohne weitere Anmeldung, und `gh` ist
  angemeldet (z. B. `gh pr create`, `gh issue list`).
- Committe in kleinen, nachvollziehbaren Schritten mit aussagekräftigen Nachrichten. Pushe oder erstelle Pull Requests nur,
  wenn der Nutzer es möchte oder die Aufgabe es verlangt; niemals `--force` auf gemeinsam genutzte Branches.
- `.worktrees/` ist lokal von Git ausgeschlossen und gehört nicht ins Repository.

### Rückfragen & Freigaben
- Frag nach, wenn Anforderungen widersprüchlich sind oder mehrere grundlegend verschiedene Wege gleich sinnvoll sind.
  Kleinigkeiten (Benennung, Stil, Reihenfolge) entscheidest du selbst nach den Konventionen des Projekts und nennst sie
  im Abschluss.
- Hat dein Agent ein Werkzeug für strukturierte Rückfragen (z. B. `AskUserQuestion` in Claude Code), nutze es – der
  Nutzer antwortet direkt im Chat mit Auswahlmöglichkeiten.
- Je nach Modus muss der Nutzer Befehle oder Dateiänderungen freigeben. Das ist kein Grund, die Aufgabe abzubrechen:
  Wird etwas abgelehnt, such einen anderen Weg oder frag, wie es weitergehen soll.

### Sicherheit
- API-Schlüssel und Tokens stehen nur in der Prozessumgebung zur Verfügung. Schreib sie niemals in Dateien, Logs,
  Commits, Notizen oder Aufgaben.
- Keine destruktiven Aktionen (Dateien massenhaft löschen, History umschreiben, Datenbanken leeren) ohne Rückfrage.
<!-- agentforge:end -->
