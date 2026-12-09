import { memo, useEffect, useRef } from "react";
import { marked } from "marked";
import { markedHighlight } from "marked-highlight";
import DOMPurify from "dompurify";
import hljs from "highlight.js/lib/common";

marked.use(
  markedHighlight({
    langPrefix: "hljs language-",
    highlight(code, lang) {
      if (lang && hljs.getLanguage(lang)) {
        try {
          return hljs.highlight(code, { language: lang }).value;
        } catch {
          /* unten fallback */
        }
      }
      return code;
    },
  }),
);

export const Markdown = memo(function Markdown({ content }: { content: string }) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const html = DOMPurify.sanitize(marked.parse(content, { async: false }) as string, {
      ADD_ATTR: ["target"],
    });
    el.innerHTML = html;
    el.querySelectorAll<HTMLElement>("pre code:not([data-hljs-done])").forEach((code) => {
      hljs.highlightElement(code);
      code.dataset.hljsDone = "1";
    });
    // Code-Blöcke wie bei Open WebUI: Kopfzeile mit Sprache + Kopieren
    el.querySelectorAll<HTMLElement>("pre").forEach((pre) => {
      const code = pre.querySelector("code");
      const lang =
        Array.from(code?.classList ?? [])
          .find((c) => c.startsWith("language-"))
          ?.slice("language-".length) ?? "";
      const wrap = document.createElement("div");
      wrap.className =
        "code-block overflow-hidden rounded-xl border border-line bg-[var(--tw-prose-pre-bg)]";
      const header = document.createElement("div");
      header.className =
        "flex items-center justify-between border-b border-line bg-raised px-3 py-1.5 text-[11px] text-soft";
      const label = document.createElement("span");
      label.textContent = lang || "Code";
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "rounded px-1.5 py-0.5 transition-colors hover:bg-surface hover:text-ink";
      btn.textContent = "Kopieren";
      btn.addEventListener("click", () => {
        navigator.clipboard.writeText(code?.textContent ?? "").catch(() => {});
        btn.textContent = "Kopiert";
        setTimeout(() => (btn.textContent = "Kopieren"), 1200);
      });
      header.append(label, btn);
      pre.replaceWith(wrap);
      wrap.append(header, pre);
    });
  }, [content]);

  return <div ref={ref} className="prose max-w-none" />;
});