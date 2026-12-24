import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Dialog as AriaDialog, Heading, Modal, ModalOverlay } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { type DropColor, ServiceDrop } from './ServiceDrop';

/** The scrim behind Dialog and Sheet. Not part of the public API. */
export const scrim =
  'fixed inset-0 z-50 flex bg-scrim transition-opacity duration-state motion-safe:animate-voile exiting:opacity-0';

const panel = tv({
  base: [
    'max-h-full w-full overflow-auto bg-surface text-ink shadow-float',
    'rounded-[44px] motion-safe:animate-eclot',
    'max-sm:max-h-[92dvh] max-sm:rounded-t-[32px] max-sm:rounded-b-none motion-safe:max-sm:animate-feuille',
  ],
  variants: {
    size: {
      sm: 'sm:max-w-[560px]',
      md: 'sm:max-w-[600px]',
      lg: 'sm:max-w-[640px]',
      xl: 'sm:max-w-[720px]',
      xxl: 'sm:max-w-[820px]',
    },
  },
});

/** Props of {@link Dialog}. */
export type DialogProps = VariantProps<typeof panel> & {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  icon?: LucideIcon;
  /** Colour of the drop of the icon. Grenadine when dangerous, mandarine otherwise. */
  color?: DropColor;
  children?: ReactNode;
  /** The buttons. One of them must close the dialog. */
  actions: ReactNode;
  /** A choice that cannot be undone: not closed by a click outside. */
  isDanger?: boolean;
};

/** A question or a short form over the page. A sheet at the bottom under 640 px. */
export function Dialog({
  isOpen,
  onOpenChange,
  title,
  icon,
  color,
  children,
  actions,
  size = 'sm',
  isDanger = false,
}: DialogProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      isDismissable={!isDanger}
      className={`${scrim} items-end justify-center sm:items-center sm:p-[20px]`}
    >
      <Modal className={panel({ size })}>
        <AriaDialog
          role={isDanger ? 'alertdialog' : 'dialog'}
          className="flex flex-col gap-[20px] p-6 outline-none max-sm:p-5"
        >
          {icon && (
            <span className="flex [&_svg]:size-5">
              <ServiceDrop
                mark=""
                icon={icon}
                color={color ?? (isDanger ? 'grenadine' : 'mandarine')}
                size="lg"
              />
            </span>
          )}
          <Heading
            slot="title"
            className="poster-section text-balance [font-size:3rem] [overflow-wrap:anywhere] max-sm:[font-size:2.3rem]"
          >
            {title}
          </Heading>
          {children}
          <div className="mt-[6px] flex flex-wrap-reverse justify-end gap-3">{actions}</div>
        </AriaDialog>
      </Modal>
    </ModalOverlay>
  );
}
