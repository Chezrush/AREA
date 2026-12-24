import { Lock, type LucideIcon, Stamp } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Banner } from '../components/Banner';
import { Button, type ButtonProps } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { type Fact, FactList } from '../components/FactList';
import { Skeleton } from '../components/Skeleton';
import { TextField } from '../components/TextField';
import { AuditNote } from './list-kit';

const viewports = {
  tablet1024: { name: 'Tablet 1024', styles: { width: '1024px', height: '900px' } },
  phone390: { name: 'Phone 390', styles: { width: '390px', height: '844px' } },
};

/** Story parameters that show a screen at a width of the boards. */
export const atWidth = (width: keyof typeof viewports) => ({
  parameters: { layout: 'fullscreen', viewport: { options: viewports } },
  globals: { theme: 'system', viewport: { value: width, isRotated: false } },
});

/** The shape of a few cards before their content. */
export function LoadingCards({ label, count = 3 }: { label: string; count?: number }) {
  return (
    <>
      <p role="status" className="sr-only">
        {label}
      </p>
      {Array.from({ length: count }, (_, card) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: the cards are never reordered.
        <div key={card} className="flex flex-col gap-3 rounded-[28px] bg-s1 p-5">
          {['w-[70%]', 'w-[50%]', 'w-[60%]', 'w-[40%]'].map((width) => (
            <span key={width} className={`block h-[14px] overflow-hidden rounded-chip ${width}`}>
              <Skeleton />
            </span>
          ))}
        </div>
      ))}
    </>
  );
}

/** A button that stays visible and says why it cannot be used. */
export function Action({
  lockedReason,
  ...props
}: {
  label: string;
  icon?: LucideIcon;
  variant?: ButtonProps['variant'];
  size?: ButtonProps['size'];
  onPress?: () => void;
  isDisabled?: boolean;
  lockedReason?: string | undefined;
}) {
  if (lockedReason === undefined) return <Button {...props} />;
  const { onPress: _onPress, icon: _icon, ...shown } = props;
  return (
    <DisabledWithReason reason={lockedReason}>
      {(id) => <Button {...shown} icon={Lock} isDisabled aria-describedby={id} />}
    </DisabledWithReason>
  );
}

export interface ConfirmProps {
  title: string;
  icon: LucideIcon;
  facts: readonly Fact[];
  confirmLabel: string;
  onClose: () => void;
  onConfirm: (reason: string) => void;
  isDanger?: boolean;
  /** Nothing applies before another administrator agrees. */
  isTwoPerson?: boolean;
  reason?: 'optional' | 'required' | 'none';
  reasonDefault?: string;
  /** The button stays off until this is typed. */
  typeToConfirm?: string;
  children?: ReactNode;
}

/** The confirmation of a serious action: what happens, a reason and the audit line. */
export function ConfirmDialog({
  title,
  icon,
  facts,
  confirmLabel,
  onClose,
  onConfirm,
  isDanger = false,
  isTwoPerson = false,
  reason = 'optional',
  reasonDefault = '',
  typeToConfirm,
  children,
}: ConfirmProps) {
  const [why, setWhy] = useState(reasonDefault);
  const [typed, setTyped] = useState('');
  const isBlocked =
    (reason === 'required' && why.trim() === '') ||
    (typeToConfirm !== undefined && typed !== typeToConfirm);
  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => !isOpen && onClose()}
      title={title}
      icon={icon}
      isDanger={isDanger}
      actions={
        <>
          <Button label="Cancel" variant="soft" size="sm" onPress={onClose} />
          <Button
            label={confirmLabel}
            variant={isDanger ? 'danger' : 'primary'}
            size="sm"
            isDisabled={isBlocked}
            onPress={() => onConfirm(why)}
          />
        </>
      }
    >
      <FactList facts={facts} />
      {isTwoPerson && (
        <Banner icon={Stamp} tone="outline">
          Two-person approval: nothing is applied until another administrator agrees. You will be
          told.
        </Banner>
      )}
      {children}
      {reason !== 'none' && (
        <TextField
          label={
            reason === 'required' ? 'Reason, required, sent to the requester' : 'Reason (optional)'
          }
          isMultiline
          value={why}
          onChange={setWhy}
        />
      )}
      {typeToConfirm !== undefined && (
        <TextField
          label={`To confirm, type "${typeToConfirm}"`}
          hint="The button turns on when the text is exact."
          value={typed}
          onChange={setTyped}
        />
      )}
      <AuditNote />
    </Dialog>
  );
}
