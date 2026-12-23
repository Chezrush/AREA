import { X } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button, Dialog, Heading, Modal, ModalOverlay } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { scrim } from './Dialog';
import { Icon } from './Icon';

const panel = tv({
  base: 'w-full overflow-auto bg-surface text-ink shadow-float',
  variants: { size: { auto: 'max-h-[85dvh] rounded-t-panel', full: 'h-dvh' } },
});

/** Props of {@link Sheet}. */
export type SheetProps = VariantProps<typeof panel> & {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  closeLabel: string;
  children: ReactNode;
};

/** A panel that comes from the bottom. */
export function Sheet({
  isOpen,
  onOpenChange,
  title,
  closeLabel,
  children,
  size = 'auto',
}: SheetProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      isDismissable
      className={`${scrim} items-end`}
    >
      <Modal className={panel({ size })}>
        <Dialog className="flex flex-col gap-4 px-5 pt-4 pb-5 outline-none">
          <div className="flex items-center justify-between gap-3">
            <Heading slot="title" className="type-title-3">
              {title}
            </Heading>
            <Button
              slot="close"
              aria-label={closeLabel}
              className="inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full hover:bg-s2 pressed:scale-95"
            >
              <Icon icon={X} />
            </Button>
          </div>
          {children}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
