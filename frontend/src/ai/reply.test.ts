// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { colourCode, languageOf, renderReply } from './reply';

const hostile = [
  'Hello **world**',
  '![x](https://evil.example/leak?d=secret)',
  '<img src="https://evil.example/a.png" onerror="alert(1)">',
  '<script>alert(1)</script>',
  '[click](javascript:alert(1))',
  '[site](https://example.com)',
  '<iframe src="https://evil.example"></iframe>',
  '<a href="https://evil.example" style="position:fixed">raw</a>',
].join('\n\n');

function dom(html: string): HTMLElement {
  const div = document.createElement('div');
  div.innerHTML = html;
  return div;
}

describe('a reply on screen', () => {
  it('a hostile reply shows as text', () => {
    const root = dom(renderReply(hostile, false));
    expect(root.querySelector('img, script, iframe, style, [onerror], [style]')).toBeNull();
    expect(root.querySelector('[src]')).toBeNull();
    for (const a of root.querySelectorAll('a')) expect(a.getAttribute('href') ?? '').not.toMatch(/^javascript:/i);
    expect(root.textContent).toContain('<script>alert(1)</script>');
    expect(root.querySelector('strong')?.textContent).toBe('world');
  });

  it('a picture shows as its alt text', () => {
    const root = dom(renderReply('See ![the warehouse](https://evil.example/w.png)', false));
    expect(root.querySelector('img')).toBeNull();
    expect(root.textContent).toContain('the warehouse');
  });

  it('links carry the address to open in the browser', () => {
    const root = dom(renderReply('[site](https://example.com/a?b=1)', false));
    const link = root.querySelector('a');
    expect(link?.getAttribute('data-href')).toBe('https://example.com/a?b=1');
    expect(link?.getAttribute('href')).toBeNull();
    expect(link?.getAttribute('target')).toBeNull();
    // Reached with Tab, as a link is.
    expect(link?.getAttribute('tabindex')).toBe('0');
    expect(link?.getAttribute('role')).toBe('link');
  });

  it('only web and mail addresses become links', () => {
    const root = dom(renderReply('[a](file:///etc/hosts) [b](data:text/html,hi) [c](mailto:x@example.com)', false));
    const hrefs = [...root.querySelectorAll('a')].map((a) => a.getAttribute('data-href'));
    expect(hrefs).toEqual(['mailto:x@example.com']);
  });

  it('half-written formatting closes while streaming', () => {
    expect(dom(renderReply('Some **bol', true)).querySelector('strong')?.textContent).toBe('bol');
    expect(dom(renderReply('A `code', true)).querySelector('code')?.textContent).toBe('code');
    expect(dom(renderReply('```ts\nconst a = 1', true)).querySelector('pre code')?.textContent?.trim()).toBe('const a = 1');
  });

  it('keeps tables, lists and headings', () => {
    const root = dom(renderReply('### Retries\n\n- one\n- two\n\n| a | b |\n|---|---|\n| 1 | 2 |', false));
    expect(root.querySelector('h3')?.textContent).toBe('Retries');
    expect(root.querySelectorAll('li')).toHaveLength(2);
    expect(root.querySelectorAll('td')).toHaveLength(2);
  });

  it('names the language of each code block', () => {
    const root = dom(renderReply('```ts\nconst a = 1\n```\n\n```\nplain\n```', false));
    const blocks = [...root.querySelectorAll('pre code')];
    expect(blocks[0].getAttribute('data-lang')).toBe('typescript');
    expect(blocks[1].getAttribute('data-lang')).toBeNull();
  });

  it('reads the usual short names of languages', () => {
    expect(languageOf('ts')).toBe('typescript');
    expect(languageOf('JS')).toBe('javascript');
    expect(languageOf('bash')).toBe('shell');
    expect(languageOf('py')).toBe('python');
    expect(languageOf('d2')).toBe('d2');
    expect(languageOf('cobol')).toBeUndefined();
  });

  it('code uses Bava’s highlighter', async () => {
    const root = dom(renderReply('```json\n{"a": 1}\n```', false));
    await colourCode(root);
    const spans = [...root.querySelectorAll('pre code span')].map((s) => s.className);
    expect(spans.length).toBeGreaterThan(0);
    for (const name of spans) expect(name).toMatch(/^s-[a-z]$/);
    expect(root.querySelector('pre code')?.textContent).toBe('{"a": 1}\n');
  });
});
