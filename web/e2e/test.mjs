// E2E-Test gegen eine laufende aiui-Instanz mit Mock-Provider.
// Voraussetzung: aiui läuft auf AIUI_E2E_BASE (Default http://127.0.0.1:8090)
// und der Mock-Provider loggt Anfragen nach AIUI_E2E_LOG (Default /tmp/mock-requests.log).
import { chromium } from "playwright";
import { readFileSync } from "node:fs";

const BASE = process.env.AIUI_E2E_BASE ?? "http://127.0.0.1:8090";
const LOG = process.env.AIUI_E2E_LOG ?? "/tmp/mock-requests.log";
const EXEC =
  process.env.CHROMIUM ??
  "/opt/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell";

let failures = 0;
function assert(cond, msg) {
  if (cond) {
    console.log("  ✓ " + msg);
  } else {
    failures++;
    console.error("  ✗ " + msg);
  }
}

const browser = await chromium.launch({ executablePath: EXEC, headless: true });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
page.on("pageerror", (e) => {
  failures++;
  console.error("  ✗ PageError: " + e.message);
});

try {
  console.log("1) Seite laden");
  await page.goto(BASE);
  await page.waitForSelector("aside >> text=Neuer Chat");
  assert(await page.locator("text=aiui").first().isVisible(), "UI gerendert");

  console.log("2) Chat anlegen und Nachricht senden");
  await page.click("aside button:has-text('Neuer Chat')");
  await page.waitForSelector("[data-composer]");
  await page.fill("[data-composer]", "Hallo KI");
  await page.press("[data-composer]", "Enter");

  // Streaming-Platzhalter erscheint und verschwindet
  await page.waitForSelector("[data-streaming]", { timeout: 5000 });
  await page.waitForSelector("[data-streaming]", { state: "detached", timeout: 10000 });

  const lastMsg = page.locator("[data-messages] [data-role='assistant']").last();
  await lastMsg.waitFor();
  const text = await lastMsg.innerText();
  assert(text.includes("Hallo, Welt!"), "Antworttext vollständig gerendert");
  assert(
    (await lastMsg.locator("strong").count()) > 0,
    "Markdown (Fett) gerendert",
  );

  console.log("3) Prefill senden");
  const logBefore = readFileSync(LOG, "utf8").trim().split("\n").length;
  await page.click("[data-prefill-toggle]");
  await page.fill("[data-prefill-row] textarea", "Antwort:");
  await page.fill("[data-composer]", "Zweite Frage");
  await page.press("[data-composer]", "Enter");
  await page.waitForSelector("[data-streaming]", { state: "detached", timeout: 10000 });

  const logLines = readFileSync(LOG, "utf8").trim().split("\n");
  const lastReq = JSON.parse(logLines[logLines.length - 1]);
  const lastTurn = lastReq.messages[lastReq.messages.length - 1];
  assert(logLines.length > logBefore, "Provider wurde erneut angefragt");
  assert(
    lastTurn.role === "assistant" && lastTurn.content === "Antwort:",
    `Prefill als letzter assistant-Turn (role=${lastTurn.role}, content=${JSON.stringify(lastTurn.content)})`,
  );

  console.log("4) Neu generieren → Variante");
  const firstAssistant = page.locator("[data-messages] [data-role='assistant']").first();
  const idBefore = await firstAssistant.getAttribute("data-message-id");
  await firstAssistant.hover();
  await firstAssistant.locator("text=Neu generieren").click();
  await page.waitForSelector("[data-streaming]", { state: "detached", timeout: 10000 });
  const countText = await firstAssistant.locator("[data-variants]").innerText();
  assert(countText.includes("2 Varianten"), `Variantenzähler sichtbar (${countText.trim()})`);

  console.log("5) Varianten wechseln");
  const idRegenerated = await firstAssistant.getAttribute("data-message-id");
  assert(idRegenerated !== idBefore, "Neu generierte Variante ist aktiv");
  await firstAssistant.locator("[data-variants] button").first().click(); // ‹
  await page.waitForTimeout(300);
  const idAfter = await page
    .locator("[data-messages] [data-role='assistant']")
    .first()
    .getAttribute("data-message-id");
  assert(idAfter === idBefore, `zurück zur ersten Variante (${idRegenerated} → ${idAfter})`);

  console.log("6) User-Nachricht bearbeiten");
  const firstUser = page.locator("[data-messages] [data-role='user']").first();
  await firstUser.hover();
  await firstUser.locator("text=Bearbeiten").click();
  await page.fill("[data-messages] textarea", "Hallo bearbeitet");
  await page.click("text=Speichern & neu antworten");
  await page.waitForSelector("[data-streaming]", { state: "detached", timeout: 10000 });
  const userText = await page.locator("[data-messages] [data-role='user']").first().innerText();
  assert(userText.includes("Hallo bearbeitet"), "editierte Nachricht im aktiven Zweig");

  console.log("7) Chat anpinnen und wieder lösen");
  await page.click('button[title="Chat-Aktionen"]');
  await page.click("text=Anpinnen");
  await page.waitForSelector("aside >> text=Angepinnt");
  assert(true, "Angepinnt-Sektion in der Seitenleiste");
  const pinnedRow = page.locator("aside .group", { hasText: "Hallo KI" });
  await pinnedRow.hover();
  await pinnedRow.locator("button[title='Chat-Menü']").click();
  await pinnedRow.locator("text=Lospinnen").click();
  await page.waitForSelector("aside >> text=Angepinnt", { state: "detached" });
  assert(true, "Chat wieder gelöst");

  console.log("8) Suche und Archiv");
  await page.fill('aside input[placeholder="Chats durchsuchen"]', "Hallo bearbeitet");
  await page.waitForTimeout(500);
  assert(
    await page.locator("aside").getByText("Hallo KI", { exact: true }).first().isVisible(),
    "Volltextsuche findet den Chat über den Inhalt",
  );
  await page.fill('aside input[placeholder="Chats durchsuchen"]', "");
  await page.waitForTimeout(400);
  await page.click('button[title="Chat-Aktionen"]');
  await page.click("text=Archivieren");
  await page.waitForSelector("aside >> text=Archiv");
  assert(true, "Archiv-Sektion sichtbar");
  const archivedRow = page.locator("aside .group", { hasText: "Hallo KI" });
  await archivedRow.hover();
  await archivedRow.locator("button[title='Chat-Menü']").click();
  await archivedRow.locator("text=Wiederherstellen").click();
  await page.waitForSelector("aside >> text=Archiv", { state: "detached" });
  assert(true, "Chat wiederhergestellt");

  console.log("9) Chat-Löschung");
  const sidebarItem = page.locator("aside .group", { hasText: "Hallo KI" });
  await sidebarItem.hover();
  await sidebarItem.locator("button[title='Chat-Menü']").click();
  await sidebarItem.locator("text=Löschen").click();
  await page.waitForTimeout(300);

  await page.screenshot({ path: "/tmp/aiui-e2e.png", fullPage: false });
  console.log("Screenshot: /tmp/aiui-e2e.png");
} finally {
  await browser.close();
}

if (failures > 0) {
  console.error(`\n${failures} Test-Prüfungen fehlgeschlagen`);
  process.exit(1);
}
console.log("\nAlle E2E-Prüfungen bestanden");