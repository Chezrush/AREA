import { Meter as AriaMeter, Label } from 'react-aria-components';

/** Props of {@link Meter}. */
export interface MeterProps {
  label: string;
  value: number;
  /** 100 by default. */
  max?: number;
  /** Replaces the percentage, such as "3 of 5". */
  valueLabel?: string;
}

/** A quantity within a known range. */
export function Meter({ label, value, max = 100, valueLabel }: MeterProps) {
  return (
    <AriaMeter
      value={value}
      maxValue={max}
      {...(valueLabel !== undefined && { valueLabel })}
      className="flex w-full flex-col gap-2 text-ink"
    >
      {({ percentage, valueText }) => (
        <>
          <div className="flex justify-between gap-3 type-label">
            <Label>{label}</Label>
            <span className="tabular-nums">{valueText}</span>
          </div>
          <div className="h-2 overflow-hidden rounded-full bg-s2">
            <div
              className="h-full origin-left rounded-full bg-ink transition-transform duration-enter ease-enter"
              style={{ transform: `scaleX(${percentage / 100})` }}
            />
          </div>
        </>
      )}
    </AriaMeter>
  );
}
