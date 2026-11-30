/**
 * A model's reply as the AI pane shows it. Model text is untrusted: raw HTML
 * shows as text, a picture as its alt text, nothing loads from the web, and a
 * link carries its address for the window to open in the browser on click.
 * While a reply streams, half-written formatting is closed so it does not
 * flicker between forms.
 */
import DOMPurify from 'dompurify';
import MarkdownIt from 'markdown-it';
import remend from 'remend';
import { toRanges, type RunKind } from '../canvas/code/highlight';
import { LANGUAGES, loadParser } from '../canvas/code/languages';

const markdown = new MarkdownIt({ html: false, linkify: true, breaks: false });

/** Only these addresses become links; anything else stays text. */
const LINKABLE = /^(https?:|mailto:)/i;

markdown.validateLink = (url: string) => LINKABLE.test(url.trim());

markdown.renderer.rules.image = (tokens, index) => `<span class="ai-alt">${markdown.utils.escapeHtml(tokens[index].content)}</span>`;

markdown.renderer.rules.link_open = (tokens, index) => {
  const href = tokens[index].attrGet('href') ?? '';
  return `<a data-href="${markdown.utils.escapeHtml(href)}" role="link" tabindex="0">`;
};

markdown.renderer.rules.fence = (tokens, index) => {
  const token = tokens[index];
  const language = languageOf(token.info.trim().split(/\s+/)[0] ?? '');
  const attr = language ? ` data-lang="${language}"` : '';
  return `<pre><code${attr}>${markdown.utils.escapeHtml(token.content)}</code></pre>\n`;
};

/** The usual short names a model writes after ``` for Bava's languages. */
const SHORT_NAMES: Record<string, string> = {
  js: 'javascript',
  jsx: 'javascript',
  ts: 'typescript',
  tsx: 'typescript',
  py: 'python',
  golang: 'go',
  rs: 'rust',
  yml: 'yaml',
  sh: 'shell',
  bash: 'shell',
  zsh: 'shell',
  console: 'shell',
  md: 'markdown',
  htm: 'html',
};

/** Bava's name for a code block's language, or undefined for one it does not colour. */
export function languageOf(fence: string): string | undefined {
  const name = fence.toLowerCase();
  const known = SHORT_NAMES[name] ?? name;
  return LANGUAGES.some((language) => language.name === known) ? known : undefined;
}

const PURIFY = {
  ALLOWED_TAGS: ['p', 'br', 'strong', 'em', 's', 'del', 'code', 'pre', 'blockquote', 'ul', 'ol', 'li', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'hr', 'table', 'thead', 'tbody', 'tr', 'th', 'td', 'a', 'span'],
  ALLOWED_ATTR: ['data-href', 'data-lang', 'class', 'start', 'align', 'role', 'tabindex'],
  ALLOW_DATA_ATTR: false,
};

/** The reply as safe HTML; `streaming` closes what is half written. */
export function renderReply(text: string, streaming: boolean): string {
  const source = streaming ? remend(text) : text;
  const html = markdown.render(source);
  return DOMPurify.sanitize(html, PURIFY) as unknown as string;
}

const CLASS_OF: Record<RunKind, string | null> = {
  keyword: 's-k',
  string: 's-s',
  number: 's-u',
  comment: 's-c',
  name: 's-n',
  type: 's-t',
  operator: 's-o',
  punctuation: 's-p',
  plain: null,
};

/** Colours every code block under root whose language Bava knows, in place. */
export async function colourCode(root: HTMLElement): Promise<void> {
  const blocks = [...root.querySelectorAll<HTMLElement>('pre code[data-lang]')];
  await Promise.all(
    blocks.map(async (block) => {
      const parser = await loadParser(block.dataset.lang);
      if (!parser || !block.isConnected && !root.contains(block)) return;
      const code = block.textContent ?? '';
      const ranges = toRanges(code, parser);
      if (ranges.length === 0) return;
      const doc = block.ownerDocument;
      const out = doc.createDocumentFragment();
      let at = 0;
      for (const { from, to, kind } of ranges) {
        if (from < at) continue;
        if (from > at) out.append(code.slice(at, from));
        const name = CLASS_OF[kind];
        if (name) {
          const span = doc.createElement('span');
          span.className = name;
          span.textContent = code.slice(from, to);
          out.append(span);
        } else out.append(code.slice(from, to));
        at = to;
      }
      if (at < code.length) out.append(code.slice(at));
      block.replaceChildren(out);
    }),
  );
}
