import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Dialog as AriaDialog, Heading, Modal, ModalOverlay } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

/** The scrim behind Dialog and Sheet. Not part of the public API. */
export const scrim =
  'fixed inset-0 z-50 flex bg-scrim transition-opacity duration-state entering:opacity-0 exiting:opacity-0';

const panel = tv({
  base: [
    'max-h-full w-full overflow-auto bg-surface text-ink shadow-float',
    'rounded-t-panel sm:rounded-panel',
  ],
  variants: { size: { sm: 'sm:max-w-sm', md: 'sm:max-w-lg' } },
});

/** Props of {@link Dialog}. */
export type DialogProps = VariantProps<typeof panel> & {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  icon?: LucideIcon;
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
      className={`${scrim} items-end justify-center sm:items-center sm:p-4`}
    >
      <Modal className={panel({ size })}>
        <AriaDialog
          role={isDanger ? 'alertdialog' : 'dialog'}
          className="flex flex-col gap-4 p-5 outline-none"
        >
          {icon && <Icon icon={icon} />}
          <Heading slot="title" className="type-title-2">
            {title}
          </Heading>
          {children}
          <div className="flex flex-wrap justify-end gap-3">{actions}</div>
        </AriaDialog>
      </Modal>
    </ModalOverlay>
  );
}
