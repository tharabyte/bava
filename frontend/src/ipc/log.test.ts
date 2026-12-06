import { describe, expect, it, vi } from 'vitest';
import { createReporter, installErrorHandlers, normalise } from './log';

describe('normalise', () => {
  // A message can quote input (a JSON syntax error shows the text it choked
  // on), so only the error's kind and its stack frames leave the page.
  it('keeps the kind and frames of an Error, never its message', () => {
    const error = new SyntaxError('Unexpected token in SECRET-DOC-TEXT');
    error.stack = 'SyntaxError: Unexpected token in SECRET-DOC-TEXT\n    at parse (app.js:1:2)\nparse@app.js:1:2';
    const entry = normalise(error);
    expect(entry.kind).toBe('SyntaxError');
    expect(entry.stack).not.toContain('SECRET-DOC-TEXT');
    expect(entry.stack).toContain('app.js:1:2');
  });

  // A message spanning lines leaves no line behind, whatever the line ends.
  for (const [name, end] of [['LF', '\n'], ['CRLF', '\r\n']] as const) {
    it(`drops every line of a multi-line message, ${name}`, () => {
      const error = new Error(`first line${end}SECRET-SECOND-LINE`);
      error.stack = [`Error: first line`, 'SECRET-SECOND-LINE', '    at parse (app.js:1:2)', 'parse@app.js:1:2', ''].join(end);
      const entry = normalise(error);
      expect(entry.stack).not.toContain('SECRET-SECOND-LINE');
      expect(entry.stack).not.toContain('first line');
      expect(entry.stack).toBe(['    at parse (app.js:1:2)', 'parse@app.js:1:2'].join('\n'));
    });
  }

  // Anything can be thrown; its type is recorded, never its value.
  it('records only the type of a non-Error value', () => {
    expect(normalise('SECRET-STRING')).toEqual({ kind: 'string', stack: '' });
    expect(normalise({ secret: 'SECRET' })).toEqual({ kind: 'object', stack: '' });
    expect(normalise(undefined)).toEqual({ kind: 'undefined', stack: '' });
    expect(normalise(null)).toEqual({ kind: 'null', stack: '' });
  });
});

describe('createReporter', () => {
  it('sends the entry with its source', async () => {
    const send = vi.fn().mockResolvedValue(undefined);
    await createReporter(send)(new Error('bad'), 'canvas');
    expect(send).toHaveBeenCalledWith(expect.objectContaining({ level: 'error', kind: 'Error', source: 'canvas' }));
  });

  // If the log itself is broken, reporting that must not loop.
  it('falls back to the console once when sending fails, and never throws', async () => {
    const send = vi.fn().mockRejectedValue(new Error('no backend'));
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {});
    const report = createReporter(send);
    await expect(report(new Error('one'), 'x')).resolves.toBeUndefined();
    await report(new Error('two'), 'x');
    expect(send).toHaveBeenCalledTimes(2);
    expect(consoleError).toHaveBeenCalledTimes(1);
  });
});

describe('installErrorHandlers', () => {
  it('reports an uncaught error and an unhandled rejection once each', () => {
    const target = new EventTarget();
    const report = vi.fn();
    const onUnexpected = vi.fn();
    const remove = installErrorHandlers(target, { report, onUnexpected });

    const errorEvent = Object.assign(new Event('error'), { error: new Error('thrown') });
    target.dispatchEvent(errorEvent);
    const rejection = Object.assign(new Event('unhandledrejection'), { reason: 'rejected' });
    target.dispatchEvent(rejection);

    expect(report).toHaveBeenCalledTimes(2);
    expect(report).toHaveBeenNthCalledWith(1, expect.any(Error), 'window');
    expect(report).toHaveBeenNthCalledWith(2, 'rejected', 'rejection');
    expect(onUnexpected).toHaveBeenCalledTimes(2);

    remove();
    target.dispatchEvent(errorEvent);
    expect(report).toHaveBeenCalledTimes(2);
  });

  // The browser's notice that a resize was held to the next frame (WebKit
  // raises it readily): nothing failed and nothing was lost.
  it('passes over the ResizeObserver loop notice, and nothing else that looks like it', () => {
    const target = new EventTarget();
    const report = vi.fn();
    const onUnexpected = vi.fn();
    installErrorHandlers(target, { report, onUnexpected });
    for (const message of ['ResizeObserver loop completed with undelivered notifications.', 'ResizeObserver loop limit exceeded']) {
      target.dispatchEvent(Object.assign(new Event('error'), { error: null, message }));
    }
    expect(report).not.toHaveBeenCalled();
    expect(onUnexpected).not.toHaveBeenCalled();
    // A real error, even one naming ResizeObserver, still counts.
    target.dispatchEvent(Object.assign(new Event('error'), { error: new TypeError('ResizeObserver loop'), message: 'ResizeObserver loop' }));
    expect(onUnexpected).toHaveBeenCalledTimes(1);
  });
});
