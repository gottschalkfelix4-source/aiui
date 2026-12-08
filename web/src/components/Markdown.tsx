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
  }, [content]);

  return <div ref={ref} className="prose prose-invert max-w-none [&_pre]:bg-zinc-900 [&_pre]:border [&_pre]:border-zinc-800" />;
});