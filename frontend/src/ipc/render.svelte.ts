/**
 * The render client: the frontend half of the one IPC surface.
 *
 * It owns three things the canvas rule is explicit about: a 250ms debounce,
 * an incrementing request id, and dropping responses that are not the latest.
 * Without the id check a slow TALA render can land after a faster later one and
 * the diagram flickers between states, which looks like a layout bug and is not.
 */
import { RenderService } from '../../bindings/github.com/tharabyte/bava/internal/app';
import type {
  Diagnostic,
  Layout as WireLayout,
  Result,
} from '../../bindings/github.com/tharabyte/bava/internal/render/models';

/** The layout with its lists present, which is what every reader wants. */
export type Layout = { shapes: NonNullable<WireLayout['shapes']>; connections: NonNullable<WireLayout['connections']> };


/**
 * Milliseconds of quiet before a render is issued.
 *
 * The default, and the fallback when settings cannot be read. The user's value
 * comes from the settings file via `createRenderClient({ debounceMs })`, read
 * as each render is asked for.
 */
export const DEBOUNCE_MS = 250;

export type RenderResult = {
  svg: string;
  errors: Diagnostic[];
  /** The geometry a diagram is built from. Absent in older responses. */
  layout?: Layout;
};

/** Sends one render; aborting `signal` cancels the call, and Go stops the render. */
export type SendFn = (source: string, engine: string, direction: string, signal: AbortSignal) => Promise<RenderResult>;

/**
 * Normalises the binding's nullable fields into the shape the UI wants.
 *
 * Every field the UI reads has to be carried here: this is the only place the
 * real response is translated, and a field left out is simply absent at a
 * running window however green the suite is.
 */
function normalise(result: Result): RenderResult {
  const layout = result.layout as WireLayout | null | undefined;
  return {
    svg: result.svg ?? '',
    errors: result.errors ?? [],
    layout: {
      shapes: layout?.shapes ?? [],
      connections: layout?.connections ?? [],
    },
  };
}

const sendOverIPC: SendFn = async (source, engine, direction, signal) => {
  const call = RenderService.Render(source, { engine, ...(direction ? { direction } : {}) });
  signal.addEventListener('abort', () => void call.cancel(), { once: true });
  return normalise(await call);
};

/** How one request is laid out: an engine and a direction, both optional. */
export type RenderLayout = { engine?: string; direction?: string };

export type RenderClientOptions = {
  /** Injectable for tests; defaults to the real binding. */
  send?: SendFn;
  engine?: string;
  /** From the settings file, or read from it at each request; falls back to DEBOUNCE_MS. */
  debounceMs?: number | (() => number);
};

export function createRenderClient(options: RenderClientOptions = {}) {
  const send = options.send ?? sendOverIPC;
  const engine = options.engine ?? '';
  const debounceMs = () => {
    const ms = typeof options.debounceMs === 'function' ? options.debounceMs() : options.debounceMs;
    return ms !== undefined && ms > 0 ? ms : DEBOUNCE_MS;
  };

  // $state.raw, not $state: these are replaced wholesale on every render and
  // consumed imperatively by the canvas. Deep-proxying a layout of a thousand
  // shapes on every property access buys nothing.
  let svg = $state.raw('');
  let errors = $state.raw<Diagnostic[]>([]);
  // The geometry the canvas builds shapes from, kept beside the SVG it
  // previews: Insert converts the last good one.
  let layout = $state.raw<Layout>({ shapes: [], connections: [] });
  let pending = $state.raw(false);
  let failure = $state.raw<string | null>(null);

  let latestRequestID = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  /** The call in flight, aborted once nobody wants its answer. */
  let running: AbortController | null = null;

  function stopRunning() {
    running?.abort();
    running = null;
  }

  async function dispatch(source: string, options: RenderLayout) {
    const id = ++latestRequestID;
    stopRunning();
    const call = new AbortController();
    running = call;
    pending = true;
    try {
      const result = await send(source, options.engine ?? engine, options.direction ?? '', call.signal);
      // Anything but the newest response is discarded, however good it is.
      if (id !== latestRequestID) return;
      failure = null;
      errors = result.errors;
      if (result.errors.length === 0) {
        // Only a successful compile replaces the diagram. Users type through
        // invalid states constantly; blanking the canvas would be unusable.
        svg = result.svg;
        if (result.layout) layout = result.layout;
      }
    } catch (cause) {
      // A rejection here is a malformed request or a transport failure, not a
      // diagram problem: compile errors arrive as data on a successful call.
      // It must still reach the user rather than becoming an unhandled
      // rejection that silently does nothing. A render cancelled because it
      // was no longer wanted is neither.
      if (id !== latestRequestID || call.signal.aborted) return;
      failure = cause instanceof Error ? cause.message : String(cause);
    } finally {
      if (running === call) running = null;
      if (id === latestRequestID) pending = false;
    }
  }

  return {
    // Getters, so reads stay reactive across the module boundary without the
    // values themselves being proxied.
    state: {
      get svg() {
        return svg;
      },
      get errors() {
        return errors;
      },
      get layout() {
        return layout;
      },
      get pending() {
        return pending;
      },
      /** Transport or caller failure, distinct from compile diagnostics. */
      get failure() {
        return failure;
      },
    },

    /**
     * Queue a render. Repeated calls within DEBOUNCE_MS collapse into one. The
     * engine and direction default to the client's own engine and none.
     */
    request(source: string, options: RenderLayout = {}) {
      clearTimeout(timer);
      // The render under way is for source that is already out of date.
      stopRunning();
      timer = setTimeout(() => void dispatch(source, options), debounceMs());
    },

    /** Stop the render under way and any queued: its editor closed, or its page left. */
    cancel() {
      clearTimeout(timer);
      stopRunning();
      latestRequestID++;
      pending = false;
    },

    /** Cancel any render, running or queued. Call from a component's cleanup. */
    destroy() {
      this.cancel();
    },
  };
}
