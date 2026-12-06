/**
 * Frontend errors, into bava's log.
 *
 * Everything goes to Go's `LogService.Report`, which writes the session log on
 * the user's machine. Nothing is sent anywhere else; there is nowhere else.
 */
import { LogService } from '../../bindings/github.com/tharabyte/bava/internal/app';

export type LogEntry = { level: 'error' | 'warn'; kind: string; stack: string; source: string };

/**
 * What of a thrown value may be logged: its kind and its stack frames, never
 * its message or its value. JavaScript messages quote input (a JSON syntax
 * error shows the text it choked on), and a thrown value can be anything.
 */
export function normalise(value: unknown): { kind: string; stack: string } {
  if (value instanceof Error) {
    return { kind: value.name || 'Error', stack: framesOnly(value.stack ?? '', value.message) };
  }
  if (value === null) return { kind: 'null', stack: '' };
  return { kind: typeof value, stack: '' };
}

/**
 * Frame lines only: V8's `    at …` and WebKit's `name@url:line:col`. V8
 * puts "Name: message" first, and a message can span lines; no line but a
 * frame is kept, nor any frame quoting a line of the message.
 */
function framesOnly(stack: string, message: string): string {
  const quoted = message
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
  return stack
    .split(/\r?\n/)
    .filter((line) => FRAME.test(line) && !quoted.some((part) => line.includes(part)))
    .join('\n');
}

/** A stack frame line as V8 or WebKit writes it. */
const FRAME = /^\s+at\s|(?:^|@)\S*:\d+:\d+\)?$|@\[native code\]$|^\[native code\]$/;

export type Report = (error: unknown, source: string) => Promise<void>;

/**
 * A reporter over `send`. It never throws: a failure to log must not become a
 * second error. When sending fails it says so on the console once, rather than
 * reporting its own failure in a loop.
 */
export function createReporter(send: (entry: LogEntry) => Promise<unknown>): Report {
  let warned = false;
  return async (error, source) => {
    const { kind, stack } = normalise(error);
    try {
      await send({ level: 'error', kind, stack, source });
    } catch (sendError) {
      if (warned) return;
      warned = true;
      console.error('bava could not write to its log', sendError);
    }
  };
}

/** The app's reporter, over the Go binding. */
export const report: Report = createReporter((entry) => LogService.Report(entry));

/**
 * The browser's notice that a ResizeObserver's callback changed a size again
 * in the same frame: the new size is delivered next frame, nothing failed.
 * It comes as an error event with a message and no error.
 */
function resizeNotice(event: ErrorEvent): boolean {
  return !event.error && typeof event.message === 'string' && event.message.startsWith('ResizeObserver loop');
}

/**
 * Catch what nothing else caught: uncaught exceptions and unhandled promise
 * rejections. Each is reported, then `onUnexpected` decides what the user sees.
 * Returns a remover.
 */
export function installErrorHandlers(
  target: EventTarget,
  handlers: { report: (error: unknown, source: string) => unknown; onUnexpected: (error: unknown) => void },
): () => void {
  const onError = (event: Event) => {
    if (resizeNotice(event as ErrorEvent)) return;
    const error = (event as ErrorEvent).error ?? (event as ErrorEvent).message;
    void handlers.report(error, 'window');
    handlers.onUnexpected(error);
  };
  const onRejection = (event: Event) => {
    const reason = (event as PromiseRejectionEvent).reason;
    void handlers.report(reason, 'rejection');
    handlers.onUnexpected(reason);
  };
  target.addEventListener('error', onError);
  target.addEventListener('unhandledrejection', onRejection);
  return () => {
    target.removeEventListener('error', onError);
    target.removeEventListener('unhandledrejection', onRejection);
  };
}
