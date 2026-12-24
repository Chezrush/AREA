import { CircleAlert, CircleCheck, Info, X } from 'lucide-react';
import {
  UNSTABLE_Toast as AriaToast,
  UNSTABLE_ToastRegion as AriaToastRegion,
  Button,
  Text,
  UNSTABLE_ToastContent as ToastContent,
  UNSTABLE_ToastQueue as ToastQueue,
} from 'react-aria-components';
import { Icon } from './Icon';

/** What one toast says. */
export interface ToastMessage {
  message: string;
  kind?: 'info' | 'success' | 'error';
  action?: { label: string; onPress: () => void };
}

const glyphs = { info: Info, success: CircleCheck, error: CircleAlert };

/** Messages waiting to be shown by a {@link ToastRegion}. */
export interface Toasts {
  queue: ToastQueue<ToastMessage>;
  /** Shows a message for 5 seconds. One with an action stays until it is closed. */
  show: (toast: ToastMessage) => void;
}

/** Creates the queue of an application, once, outside its components. */
export function createToasts(): Toasts {
  const queue = new ToastQueue<ToastMessage>({ maxVisibleToasts: 3 });
  return {
    queue,
    show: (toast) => {
      queue.add(toast, toast.action ? {} : { timeout: 5000 });
    },
  };
}

/** Props of {@link ToastRegion}. */
export interface ToastRegionProps {
  toasts: Toasts;
  /** Names the region. */
  label: string;
  closeLabel: string;
}

const button =
  'inline-flex min-h-target min-w-target shrink-0 cursor-pointer items-center justify-center rounded-full motion-safe:pressed:scale-95 focus-visible:outline-ground focus-visible:-outline-offset-3';

/** Where toasts appear. Put one in the application. */
export function ToastRegion({ toasts, label, closeLabel }: ToastRegionProps) {
  return (
    <AriaToastRegion
      queue={toasts.queue}
      aria-label={label}
      // Above the dock of the SideNav on a phone.
      className="fixed inset-x-0 bottom-[28px] z-50 mx-auto flex w-fit max-w-[calc(100%-32px)] flex-col-reverse items-center gap-2 max-md:bottom-[96px]"
    >
      {({ toast }) => (
        <AriaToast
          toast={toast}
          className="flex items-center gap-[10px] rounded-[28px] bg-ink py-[2px] pr-[2px] pl-4 text-ground shadow-float motion-safe:animate-eclot motion-safe:[animation-timing-function:var(--area-m-ressort-vif)]!"
        >
          <Icon icon={glyphs[toast.content.kind ?? 'info']} />
          <ToastContent className="min-w-0 flex-1">
            <Text slot="title" className="type-label font-semibold">
              {toast.content.message}
            </Text>
          </ToastContent>
          {toast.content.action && (
            <Button
              onPress={() => {
                toast.content.action?.onPress();
                toasts.queue.close(toast.key);
              }}
              className={`${button} px-3 underline type-label`}
            >
              {toast.content.action.label}
            </Button>
          )}
          <Button slot="close" aria-label={closeLabel} className={button}>
            <Icon icon={X} size="sm" />
          </Button>
        </AriaToast>
      )}
    </AriaToastRegion>
  );
}
