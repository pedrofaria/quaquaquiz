// WebSocket client: one connection per page, automatic reconnect while the
// screen still needs live data (specs/20 §4).

export type Frame = {
  v: number;
  type: string;
  ts: number;
  data: Record<string, unknown>;
};

export type Connection = {
  send: (type: string, data?: Record<string, unknown>) => void;
  close: () => void;
  ready: Promise<void>;
};

export type Handlers = {
  onFrame: (frame: Frame) => void;
  onOpen?: () => void;
  onClose?: (event: CloseEvent) => void;
};

/** buildWsUrl keeps the same origin; the cookie authenticates the player. */
export function buildWsUrl(params?: Record<string, string>): string {
  const scheme = window.location.protocol === "https:" ? "wss" : "ws";
  const query = new URLSearchParams(params ?? {});
  const suffix = query.toString() ? `?${query}` : "";
  return `${scheme}://${window.location.host}/ws${suffix}`;
}

/**
 * connect opens the socket and reconnects with backoff until `close()` is
 * called. Closing with 4401/4403 means "no session": the caller decides what to
 * do (show the name form), so those codes stop the retry loop.
 */
export function connect(
  handlers: Handlers,
  params?: Record<string, string>,
): Connection {
  let socket: WebSocket | null = null;
  let stopped = false;
  let attempt = 0;
  let resolveReady: (() => void) | null = null;
  let rejectReady: ((reason: Error) => void) | null = null;

  const ready = new Promise<void>((resolve, reject) => {
    resolveReady = resolve;
    rejectReady = reject;
  });
  // Nothing awaits `ready` on every screen; avoid an unhandled rejection.
  ready.catch(() => undefined);

  const open = () => {
    socket = new WebSocket(buildWsUrl(params));

    socket.onopen = () => {
      attempt = 0;
      resolveReady?.();
      handlers.onOpen?.();
    };

    socket.onmessage = (event) => {
      try {
        handlers.onFrame(JSON.parse(event.data) as Frame);
      } catch {
        // A malformed frame is ignored: the server never sends one.
      }
    };

    socket.onclose = (event) => {
      handlers.onClose?.(event);
      if (stopped) return;
      if (event.code === 4401 || event.code === 4403) {
        rejectReady?.(new Error(String(event.code)));
        return;
      }
      attempt += 1;
      const delay = Math.min(500 * 2 ** (attempt - 1), 5000);
      window.setTimeout(() => {
        if (!stopped) open();
      }, delay);
    };

    socket.onerror = () => {
      // onclose handles the retry.
    };
  };

  open();

  return {
    ready,
    send(type, data = {}) {
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type, data }));
      }
    },
    close() {
      stopped = true;
      socket?.close();
    },
  };
}
