// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { measuredAsDrawn, runScenario, watchErrors, watchWindow, type Step, describePage } from './driver';
import { PENDING } from '../files/tree';

afterEach(() => {
  document.body.innerHTML = '';
});

function env() {
  const calls: string[] = [];
  return {
    calls,
    menu: vi.fn((id: string) => void calls.push(`menu ${id}`)),
    shot: vi.fn(async (name: string) => {
      calls.push(`shot ${name}`);
      return '';
    }),
    timeoutMs: 200,
    // jsdom lays nothing out: every element in the page counts as showing.
    visible: (el: HTMLElement) => el.isConnected,
  };
}

describe('the smoke driver', () => {
  it('clicks, types into the focused field, presses a key, and waits for text', async () => {
    document.body.innerHTML = '<button id="go">Go</button><input id="name" /><header>untitled</header>';
    const e = env();
    const input = document.querySelector<HTMLInputElement>('#name')!;
    document.querySelector('#go')!.addEventListener('click', () => input.focus());
    const keys: string[] = [];
    input.addEventListener('keydown', (event) => {
      keys.push(event.key);
      if (event.key === 'Enter') document.querySelector('header')!.textContent = input.value;
    });
    const steps: Step[] = [
      { do: 'click', target: '#go' },
      { do: 'type', text: 'First page' },
      { do: 'key', text: 'Enter' },
      { do: 'wait', target: 'header', text: 'First page' },
    ];
    expect(await runScenario(steps, e)).toBe('');
    expect(input.value).toBe('First page');
    expect(keys).toEqual(['Enter']);
  });

  // A click focuses what it lands on, as a person's does, so a key pressed
  // next (F2 on a row of the Files tree) goes there.
  it('focuses what a click lands on, before the click runs', async () => {
    document.body.innerHTML = '<div role="tree"><div role="treeitem" tabindex="-1" id="row"><span id="name">Target</span></div></div>';
    const row = document.querySelector<HTMLElement>('#row')!;
    const keys: string[] = [];
    row.addEventListener('keydown', (event) => keys.push(event.key));
    expect(await runScenario([{ do: 'click', target: '#name' }, { do: 'key', text: 'F2' }], env())).toBe('');
    expect(document.activeElement).toBe(row);
    expect(keys).toEqual(['F2']);
  });

  // A key can name what it is pressed on: it is focused, and the key goes
  // there, wherever focus was left.
  it('presses a key on its target when one is named', async () => {
    document.body.innerHTML = '<input id="elsewhere" /><div role="treeitem" tabindex="-1" id="row">Target</div>';
    document.querySelector<HTMLElement>('#elsewhere')!.focus();
    const row = document.querySelector<HTMLElement>('#row')!;
    const keys: string[] = [];
    row.addEventListener('keydown', (event) => keys.push(event.key));
    expect(await runScenario([{ do: 'key', text: 'F2', target: '#row' }], env())).toBe('');
    expect(keys).toEqual(['F2']);
    expect(document.activeElement).toBe(row);
  });

  // A click on an editable page leaves the caret at the end of its text, so
  // what is typed next goes into the page.
  it('clicks into an editable page with the caret at its end', async () => {
    document.body.innerHTML = '<div id="page" contenteditable="true"><p>Hello</p></div>';
    const page = document.querySelector<HTMLElement>('#page')!;
    expect(await runScenario([{ do: 'click', target: '#page' }], env())).toBe('');
    expect(document.activeElement).toBe(page);
    const selection = document.getSelection()!;
    expect(page.contains(selection.anchorNode)).toBe(true);
    expect(selection.isCollapsed).toBe(true);
    expect(selection.anchorOffset).toBe(selection.anchorNode!.nodeType === Node.TEXT_NODE ? 5 : selection.anchorNode!.childNodes.length);
  });

  // A page's typing shortcuts ($x$, ```) react to typing, not to text put in
  // at once as a paste is: the driver types as a person does.
  it('types into an editable page one character at a time', async () => {
    document.body.innerHTML = '<div id="page" contenteditable="true"><p>x</p></div>';
    const typed: string[] = [];
    const exec = vi.fn((_command: string, _ui: boolean, text: string) => {
      typed.push(text);
      return true;
    });
    Object.defineProperty(document, 'execCommand', { value: exec, configurable: true });
    expect(await runScenario([{ do: 'click', target: '#page' }, { do: 'type', text: '$x$' }], env())).toBe('');
    expect(typed).toEqual(['$', 'x', '$']);
  });

  it('clicks an element by its text', async () => {
    document.body.innerHTML = '<button>Cancel</button><button>Create</button>';
    let clicked = '';
    for (const b of document.querySelectorAll('button')) b.addEventListener('click', () => (clicked = b.textContent ?? ''));
    expect(await runScenario([{ do: 'click', target: 'text=Create' }], env())).toBe('');
    expect(clicked).toBe('Create');
  });

  // A closed menu keeps its items in the page, hidden: "New Space" is both a
  // start-screen button and a hidden switcher item, and the button is meant.
  it('clicks the match that is showing, not a hidden one with the same text', async () => {
    document.body.innerHTML = '<button id="start">New Space</button><div hidden><span id="menu">New Space</span></div>';
    let clicked = '';
    for (const el of document.querySelectorAll('#start, #menu')) el.addEventListener('click', () => (clicked = el.id));
    const e = { ...env(), visible: (el: HTMLElement) => el.isConnected && !el.closest('[hidden]') };
    expect(await runScenario([{ do: 'click', target: 'text=New Space' }], e)).toBe('');
    expect(clicked).toBe('start');
  });

  it('pastes text into what has focus, as ⌘V over the page does', async () => {
    document.body.innerHTML = '<div id="page" tabindex="0"></div>';
    const pageEl = document.querySelector<HTMLElement>('#page')!;
    let pasted = '';
    pageEl.addEventListener('paste', (event) => {
      pasted = (event as ClipboardEvent).clipboardData?.getData('text/plain') ?? '';
    });
    pageEl.focus();
    expect(await runScenario([{ do: 'paste', text: 'https://youtu.be/abc123' }], env())).toBe('');
    expect(pasted).toBe('https://youtu.be/abc123');
  });

  it('pauses for as long as a pause step says, as a page loads', async () => {
    const started = Date.now();
    expect(await runScenario([{ do: 'pause', timeoutMs: 60 }], env())).toBe('');
    expect(Date.now() - started).toBeGreaterThanOrEqual(55);
  });

  it('sends menu commands and takes shots in order', async () => {
    const e = env();
    await runScenario([{ do: 'menu', target: 'file.save' }, { do: 'shot', name: 'saved' }], e);
    expect(e.calls).toEqual(['menu file.save', 'shot saved']);
  });

  it('stops at the first step that fails, and says which', async () => {
    const e = env();
    const failure = await runScenario([{ do: 'shot', name: 'a' }, { do: 'wait', target: '#never' }, { do: 'shot', name: 'b' }], e);
    expect(failure).toMatch(/^step 2 \(wait #never\)/);
    expect(e.calls).not.toContain('shot b');
  });

  // A failure on CI is read from the run's screenshots: the window as the
  // step found it is the first thing to look at.
  it('takes a screenshot named failure before reporting a failed step', async () => {
    const e = env();
    const failure = await runScenario([{ do: 'shot', name: 'a' }, { do: 'wait', target: '#never' }], e);
    expect(failure).toMatch(/^step 2 \(wait #never\)/);
    expect(e.calls).toEqual(['shot a', 'shot failure']);
  });

  it('still reports the failed step when the screenshot itself fails', async () => {
    const e = { ...env(), shot: vi.fn(async () => Promise.reject(new Error('no window'))) };
    expect(await runScenario([{ do: 'wait', target: '#never' }], e)).toMatch(/^step 1 \(wait #never\): never showed/);
  });

  it('drags with the pointer from one point to another on its target', async () => {
    document.body.innerHTML = '<div class="canvas-host"></div>';
    const host = document.querySelector<HTMLElement>('.canvas-host')!;
    const seen: string[] = [];
    for (const type of ['pointerdown', 'pointermove', 'pointerup']) {
      host.addEventListener(type, (event) => seen.push(`${type} ${(event as MouseEvent).clientX},${(event as MouseEvent).clientY}`));
    }
    expect(await runScenario([{ do: 'drag', target: '.canvas-host', from: [10, 20], to: [110, 70] }], env())).toBe('');
    expect(seen[0]).toBe('pointerdown 10,20');
    expect(seen.at(-1)).toBe('pointerup 110,70');
  });

  // Shift squares a shape, Alt pins an arrow's end, Cmd/Ctrl frees it: a
  // scenario holds them as a person does, through the whole key or drag.
  it('presses a key with the modifiers it names, ⌘ or Ctrl for mod', async () => {
    document.body.innerHTML = '<div tabindex="0" id="canvas"></div>';
    const seen: KeyboardEvent[] = [];
    document.querySelector('#canvas')!.addEventListener('keydown', (event) => seen.push(event as KeyboardEvent));
    expect(await runScenario([{ do: 'key', text: 'g', target: '#canvas', modifiers: ['shift', 'mod'] }], env())).toBe('');
    expect(seen[0].shiftKey).toBe(true);
    expect(seen[0].metaKey || seen[0].ctrlKey).toBe(true);
    expect(seen[0].altKey).toBe(false);
  });

  it('drags with the modifiers it names held throughout', async () => {
    document.body.innerHTML = '<div class="canvas-host"></div>';
    const host = document.querySelector<HTMLElement>('.canvas-host')!;
    const seen: MouseEvent[] = [];
    for (const type of ['pointerdown', 'pointermove', 'pointerup']) host.addEventListener(type, (event) => seen.push(event as MouseEvent));
    expect(await runScenario([{ do: 'drag', target: '.canvas-host', from: [0, 0], to: [50, 50], modifiers: ['alt'] }], env())).toBe('');
    expect(seen.length).toBeGreaterThan(2);
    expect(seen.every((event) => event.altKey && !event.shiftKey)).toBe(true);
  });

  // The saved page, read back by the host from the scratch folder: what the
  // walk did has to be in the file, not only on the screen.
  it('reads a saved file back and passes once it holds the text', async () => {
    const reads: string[] = [];
    const answers = ['', 'type: rect'];
    const e = {
      ...env(),
      readFile: vi.fn(async (path: string) => {
        reads.push(path);
        return { text: answers.shift() ?? 'type: rect', error: '' };
      }),
    };
    expect(await runScenario([{ do: 'file', target: 'Smoke/First page.md', text: 'type: rect' }], e)).toBe('');
    expect(reads[0]).toBe('Smoke/First page.md');
  });

  it('fails a file step whose file never holds the text, or cannot be read', async () => {
    const holds = { ...env(), readFile: vi.fn(async () => ({ text: 'nothing here', error: '' })) };
    expect(await runScenario([{ do: 'file', target: 'a.md', text: 'type: rect' }], holds)).toMatch(/never held "type: rect"/);
    const unreadable = { ...env(), readFile: vi.fn(async () => ({ text: '', error: 'outside the scratch folder' })) };
    expect(await runScenario([{ do: 'file', target: '../a.md', text: 'x' }], unreadable)).toMatch(/outside the scratch folder/);
  });

  // A PDF the app wrote, read back by the host until it holds what it must:
  // printing takes a while.
  it('reads a PDF back until it holds what it must, and fails with why not', async () => {
    const answers = ['pdf First page.pdf: no such file', ''];
    const checkPdf = vi.fn(async () => answers.shift() ?? '');
    expect(await runScenario([{ do: 'pdffile', target: 'First page.pdf', text: 'min=2' }], { ...env(), checkPdf })).toBe('');
    expect(checkPdf).toHaveBeenCalledWith('First page.pdf', 'min=2');
    const never = { ...env(), timeoutMs: 50, checkPdf: vi.fn(async () => 'pdf First page.pdf: 1 sheets; want at least 2') };
    expect(await runScenario([{ do: 'pdffile', target: 'First page.pdf', text: 'min=2' }], never)).toMatch(/want at least 2/);
  });

  // The user's own agent, as the host plays it: a tool called until its
  // answer holds the text, the plug opening a moment after the setting.
  it('calls an agent tool until its answer holds the text, and fails with why not', async () => {
    const answers = ['agents are not allowed', ''];
    const agent = vi.fn(async () => answers.shift() ?? '');
    const step = { do: 'agent' as const, target: 'read_page', name: '{"path":"First page.md"}', text: '[b1]' };
    expect(await runScenario([step], { ...env(), agent })).toBe('');
    expect(agent).toHaveBeenCalledWith('read_page', '{"path":"First page.md"}', '[b1]');
    const never = { ...env(), timeoutMs: 50, agent: vi.fn(async () => 'read_page failed: There is no page First page.md.') };
    expect(await runScenario([step], never)).toMatch(/There is no page/);
  });

  // A stand-in model app, as the host plays it: started, and its address
  // typed into the field, which hears the change.
  it('types the stand-in model app’s address into the field', async () => {
    document.body.innerHTML = '<input id="address" value="http://localhost:11434">';
    const field = document.getElementById('address') as HTMLInputElement;
    const changed = vi.fn();
    field.addEventListener('change', changed);
    const model = vi.fn(async () => 'http://127.0.0.1:50123');
    expect(await runScenario([{ do: 'model', target: '#address' }], { ...env(), model })).toBe('');
    expect(field.value).toBe('http://127.0.0.1:50123');
    expect(changed).toHaveBeenCalled();
    expect(await runScenario([{ do: 'model', target: '#address' }], env())).toMatch(/no stand-in model app/);
  });

  // A key searched for in bava's own files, by the host.
  it('fails a nokey step with the file that holds the key', async () => {
    const noKey = vi.fn(async () => '/config/bava/settings.json holds the key');
    expect(await runScenario([{ do: 'nokey', text: 'k' }], { ...env(), noKey })).toMatch(/settings.json holds the key/);
    expect(await runScenario([{ do: 'nokey', text: 'k' }], { ...env(), noKey: vi.fn(async () => '') })).toBe('');
  });

  it('types an address with a path after it', async () => {
    document.body.innerHTML = '<input id="address" value="">';
    const model = vi.fn(async () => 'http://127.0.0.1:50123');
    expect(await runScenario([{ do: 'model', target: '#address', text: '/v1' }], { ...env(), model })).toBe('');
    expect((document.getElementById('address') as HTMLInputElement).value).toBe('http://127.0.0.1:50123/v1');
  });

  // A zip the app wrote, read back by the host until it holds what it must.
  it('reads a zip back until it holds what it must, and fails with why not', async () => {
    const answers = ['zip Smoke.zip: no such file', ''];
    const checkZip = vi.fn(async () => answers.shift() ?? '');
    expect(await runScenario([{ do: 'zip', target: 'Smoke.zip', text: 'holds=a.md' }], { ...env(), checkZip })).toBe('');
    expect(checkZip).toHaveBeenCalledWith('Smoke.zip', 'holds=a.md');
    const never = { ...env(), timeoutMs: 50, checkZip: vi.fn(async () => 'zip Smoke.zip does not hold a.md') };
    expect(await runScenario([{ do: 'zip', target: 'Smoke.zip', text: 'holds=a.md' }], never)).toMatch(/does not hold a.md/);
  });

  // The host prints a sample page to a PDF and reads it back; the step
  // passes on the host's empty answer and fails with its reason.
  it('has the host print a PDF and passes or fails on its answer', async () => {
    const printSample = vi.fn(async () => '');
    const e = { ...env(), printSample };
    expect(await runScenario([{ do: 'pdf', target: 'a4.pdf', name: 'A4/portrait/normal', text: 'pages=2 size=210x297' }], e)).toBe('');
    expect(printSample).toHaveBeenCalledWith('a4.pdf', 'A4/portrait/normal', 'pages=2 size=210x297');
    const failing = { ...env(), printSample: vi.fn(async () => '1 pages, not 2') };
    expect(await runScenario([{ do: 'pdf', target: 'a4.pdf', name: 'A4/portrait/normal', text: 'pages=2 size=210x297' }], failing)).toMatch(/1 pages, not 2/);
  });
});

// The driver ships only in a smoke test build: the app loads it behind the
// build flag, never unconditionally.
describe('loading the driver', () => {
  it('is only imported behind VITE_BAVA_E2E', async () => {
    const { readFileSync } = await import('node:fs');
    const main = readFileSync('src/main.ts', 'utf8');
    const imports = main.split('\n').filter((line) => line.includes('e2e/driver'));
    expect(imports.length).toBe(1);
    expect(main).toMatch(/if \(import\.meta\.env\.VITE_BAVA_E2E === '1'\)[^\n]*\n?[^\n]*import\('\.\/e2e\/driver'\)/);
    expect(main).not.toMatch(/^import .*e2e\/driver/m);
  });
});

describe('a click', () => {
  it('waits for a disabled button to be enabled, as a person would', async () => {
    document.body.innerHTML = '<button id="create" disabled>Create</button>';
    const button = document.querySelector<HTMLButtonElement>('#create')!;
    const clicked = vi.fn();
    button.addEventListener('click', clicked);
    setTimeout(() => (button.disabled = false), 50);
    expect(await runScenario([{ do: 'click', target: '#create' }], env())).toBe('');
    expect(clicked).toHaveBeenCalledTimes(1);
  });

  it('fails when the button never becomes enabled', async () => {
    document.body.innerHTML = '<button id="create" disabled>Create</button>';
    expect(await runScenario([{ do: 'click', target: '#create' }], env())).toBe('step 1 (click #create): never enabled');
  });
});

describe("the driver's report of what went wrong in the page", () => {
  it('names each error and rejection the page raised, message included', () => {
    const target = new EventTarget();
    const watch = watchErrors(target);
    target.dispatchEvent(Object.assign(new Event('error'), { message: 'ResizeObserver loop completed', error: null }));
    target.dispatchEvent(Object.assign(new Event('unhandledrejection'), { reason: new TypeError('x is undefined') }));
    target.dispatchEvent(Object.assign(new Event('unhandledrejection'), { reason: 'a bare string' }));
    expect(watch.seen()).toEqual(['error: ResizeObserver loop completed', 'rejection: TypeError: x is undefined', 'rejection: a bare string']);
    watch.stop();
    target.dispatchEvent(Object.assign(new Event('error'), { message: 'after', error: null }));
    expect(watch.seen()).toHaveLength(3);
  });

  it('adds them to a failed step', async () => {
    const failure = await runScenario([{ do: 'wait', target: '#never' }], { ...env(), errors: () => ['error: boom'] });
    expect(failure).toBe('step 1 (wait #never): never showed; the page raised: error: boom');
  });
});


// A failed step says what the page looked like to it: what had focus, and
// whether a new page or folder was being named, which the tree's naming
// depends on.
describe('the page described at a failure', () => {
  it('names what has focus and a row waiting to be named', () => {
    document.body.innerHTML =
      '<div class="space-tree"><div class="row"><input class="rename" aria-label="Name"></div></div><div class="bava-doc" contenteditable="true"></div>';
    // Set as the tree sets it: the HTML parser would turn its NUL into another character.
    document.querySelector('.row')!.setAttribute('data-path', PENDING);
    (document.querySelector('.bava-doc') as HTMLElement).focus();
    expect(describePage(document)).toBe('focus on div.bava-doc; a new entry waits to be named, its name field open');
    (document.querySelector('input.rename') as HTMLElement).focus();
    expect(describePage(document)).toBe('focus on input.rename "Name"; a new entry waits to be named, its name field open');
  });

  it('says so when nothing has focus and nothing is being named', () => {
    document.body.innerHTML = '<p>Nothing</p>';
    (document.activeElement as HTMLElement | null)?.blur();
    expect(describePage(document)).toBe('focus on nothing');
  });

  it('adds it to a failed step', async () => {
    const failure = await runScenario([{ do: 'wait', target: '#never' }], { ...env(), describe: () => 'focus on nothing' });
    expect(failure).toBe('step 1 (wait #never): never showed; the page: focus on nothing');
  });
});

// Whether the window lost focus, and in which step: a naming in the Files
// tree ends when its field loses focus, and a window losing focus takes it.
describe("the window's focus during a walk", () => {
  it('records each loss and return with the step it happened in', () => {
    const target = new EventTarget();
    let step = 4;
    const watch = watchWindow(target, () => step);
    target.dispatchEvent(new Event('blur'));
    step = 5;
    target.dispatchEvent(new Event('focus'));
    expect(watch.seen()).toEqual(['lost focus in step 4', 'regained it in step 5']);
    watch.stop();
    target.dispatchEvent(new Event('blur'));
    expect(watch.seen()).toHaveLength(2);
  });

  it('adds it to a failed step, and says so when it never changed', async () => {
    const failed = await runScenario([{ do: 'wait', target: '#never' }], { ...env(), windowFocus: () => ['lost focus in step 1'] });
    expect(failed).toBe('step 1 (wait #never): never showed; the window: lost focus in step 1');
    const steady = await runScenario([{ do: 'wait', target: '#never' }], { ...env(), windowFocus: () => [] });
    expect(steady).toBe('step 1 (wait #never): never showed; the window: kept focus throughout');
  });
});

describe('measuredAsDrawn', () => {
  const file = (w: number) => `# P\n\n\`\`\`bava-canvas\n${JSON.stringify({ version: 1, elements: [{ id: 'n', type: 'text', text: 'Hi', x: 0, y: 0, w, h: 18, z: 1, measuredWidth: w, measuredHeight: 18 }] })}\n\`\`\`\n`;
  const measure = () => ({ width: 14, height: 18 });
  it('passes a text stored at the size the window measures', () => {
    expect(measuredAsDrawn(file(14), 'n', measure)).toBe('');
  });
  it('fails one stored at another size, saying both', () => {
    expect(measuredAsDrawn(file(20), 'n', measure)).toBe('stored 20x18, measured here 14x18');
  });
});
