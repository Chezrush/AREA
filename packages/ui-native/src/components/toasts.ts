/** What one toast says. */
export interface ToastMessage {
  message: string;
  kind?: 'info' | 'success' | 'error';
  action?: { label: string; onPress: () => void };
}

/** A toast in the queue. */
export interface QueuedToast extends ToastMessage {
  key: number;
}

/** Messages waiting to be shown by a ToastRegion. */
export interface Toasts {
  /** Shows a message for 5 seconds. One with an action stays until it is closed. */
  show: (toast: ToastMessage) => void;
  close: (key: number) => void;
  subscribe: (listener: () => void) => () => void;
  /** The toasts on screen, the oldest first. */
  visible: () => readonly QueuedToast[];
}

const maxVisible = 3;
const duration = 5000;

/** Creates the queue of an application, once, outside its components. */
export function createToasts(): Toasts {
  let queue: readonly QueuedToast[] = [];
  let shown: readonly QueuedToast[] = [];
  let nextKey = 0;
  const listeners = new Set<() => void>();
  const timers = new Map<number, ReturnType<typeof setTimeout>>();
  const publish = () => {
    shown = queue.slice(0, maxVisible);
    // The time of a toast starts when it reaches the screen.
    for (const toast of shown) {
      if (toast.action || timers.has(toast.key)) continue;
      timers.set(
        toast.key,
        setTimeout(() => close(toast.key), duration),
      );
    }
    for (const listener of listeners) listener();
  };
  function close(key: number) {
    clearTimeout(timers.get(key));
    timers.delete(key);
    queue = queue.filter((toast) => toast.key !== key);
    publish();
  }
  return {
    show: (toast) => {
      nextKey += 1;
      queue = [...queue, { ...toast, key: nextKey }];
      publish();
    },
    close,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    visible: () => shown,
  };
}
