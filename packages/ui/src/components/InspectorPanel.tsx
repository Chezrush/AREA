import { ArrowLeft, X } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Button } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link InspectorPanel}. */
export type InspectorPanelProps = {
  title: string;
  subtitle?: string;
  /** A ServiceDrop. */
  mark?: ReactNode;
  children: ReactNode;
} & ({ onClose?: never; closeLabel?: never } | { onClose: () => void; closeLabel: string }) &
  // Back to the previous screen of the panel, such as from the reactions of a service to the services.
  ({ onBack?: never; backLabel?: never } | { onBack: () => void; backLabel: string });

const headerButton =
  'inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full hover:bg-s2 motion-safe:pressed:scale-95';

/** The settings of the selected step: beside the canvas, a bottom sheet under 900 px. */
export function InspectorPanel({
  title,
  subtitle,
  mark,
  children,
  onClose,
  closeLabel,
  onBack,
  backLabel,
}: InspectorPanelProps) {
  const id = useId();
  return (
    <aside
      aria-labelledby={id}
      className={[
        'flex w-full max-w-[392px] min-w-0 flex-col gap-5 rounded-panel bg-surface px-5 pt-[22px] pb-[26px] text-ink',
        'max-[899px]:fixed max-[899px]:inset-x-0 max-[899px]:bottom-0 max-[899px]:z-20 max-[899px]:max-h-[64dvh] max-[899px]:max-w-none',
        'max-[899px]:overflow-auto max-[899px]:rounded-t-[34px] max-[899px]:rounded-b-none max-[899px]:pt-[10px] max-[899px]:shadow-float',
        'max-[899px]:pb-[max(26px,env(safe-area-inset-bottom))] motion-safe:max-[899px]:animate-feuille',
      ].join(' ')}
    >
      <span
        aria-hidden="true"
        className="hidden h-[5px] w-[40px] shrink-0 self-center rounded-full bg-edge max-[899px]:block"
      />
      <div className="flex items-center gap-3">
        {onBack && (
          <Button aria-label={backLabel} onPress={onBack} className={`-ml-2 ${headerButton}`}>
            <Icon icon={ArrowLeft} />
          </Button>
        )}
        {mark}
        <div className="min-w-0 flex-1">
          <h2 id={id} className="type-title-3 [overflow-wrap:anywhere]">
            {title}
          </h2>
          {subtitle !== undefined && <p className="type-caption text-ink-2">{subtitle}</p>}
        </div>
        {onClose && (
          <Button aria-label={closeLabel} onPress={onClose} className={headerButton}>
            <Icon icon={X} />
          </Button>
        )}
      </div>
      {children}
    </aside>
  );
}
