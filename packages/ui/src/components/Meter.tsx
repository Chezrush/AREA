import { TriangleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { Meter as AriaMeter, Label, useLocale } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Meter}. */
export type MeterProps = {
  label: ReactNode;
  /** Keeps the label for assistive technologies only, as in a table cell. */
  isLabelHidden?: boolean;
  value: number;
  /** 100 by default. */
  max?: number;
  /** Replaces the percentage, such as "3 of 5". */
  valueLabel?: string;
  /** Leaves the value unwritten, when the text around already says it. */
  isValueHidden?: boolean;
  /** "inline" is a short bar with its value beside it, as in a table cell. */
  layout?: 'stacked' | 'inline';
} & (
  | { dangerFrom?: never; dangerLabel?: never }
  | {
      /** The bar turns red from this value on. */
      dangerFrom: number;
      /** Read after the value once it is that high, such as "high". A warning sign is drawn too. */
      dangerLabel: string;
    }
);

/** A quantity within a known range. */
export function Meter({
  label,
  isLabelHidden = false,
  value,
  max = 100,
  valueLabel,
  isValueHidden = false,
  layout = 'stacked',
  dangerFrom,
  dangerLabel,
}: MeterProps) {
  const isDanger = dangerFrom !== undefined && value >= dangerFrom;
  const { locale } = useLocale();
  const text =
    valueLabel ?? new Intl.NumberFormat(locale, { style: 'percent' }).format(value / max);
  // React Aria writes aria-valuetext from valueLabel.
  const spoken = isDanger ? `${text}, ${dangerLabel}` : valueLabel;
  const isInline = layout === 'inline';
  return (
    <AriaMeter
      value={value}
      maxValue={max}
      {...(spoken !== undefined && { valueLabel: spoken })}
      className={`text-ink ${isInline ? 'inline-flex items-center gap-[10px]' : 'flex w-full flex-col gap-2'}`}
    >
      {({ percentage }) => {
        const shown = !isValueHidden && (
          <span
            aria-hidden="true"
            className="inline-flex items-center gap-1 type-label tabular-nums"
          >
            {isDanger && <Icon icon={TriangleAlert} size="sm" />}
            {text}
          </span>
        );
        return (
          <>
            {isInline || (isLabelHidden && isValueHidden) ? (
              <Label className="sr-only">{label}</Label>
            ) : (
              <div className="flex justify-between gap-3 type-label">
                <Label className={isLabelHidden ? 'sr-only' : ''}>{label}</Label>
                {shown}
              </div>
            )}
            <div
              className={`h-2 overflow-hidden rounded-chip bg-s2 ${isInline ? 'w-[100px] shrink-0' : 'min-w-[80px]'}`}
            >
              <div
                className={`h-full origin-left rounded-chip ${isDanger ? 'bg-grenadine' : 'bg-ink'} transition-transform duration-enter ease-enter motion-safe:animate-barre motion-safe:[animation-delay:160ms]!`}
                style={{ transform: `scaleX(${percentage / 100})` }}
              />
            </div>
            {isInline && shown}
          </>
        );
      }}
    </AriaMeter>
  );
}
