import { type ReactNode, useId } from 'react';
import { onSyrup, type Tone, tones } from './tones';

const callout =
  'flex flex-wrap items-center gap-x-[26px] gap-y-[14px] rounded-[38px] px-[26px] py-[22px] max-sm:px-5';

/** Props of {@link HeroCallout}. */
export interface HeroCalloutProps {
  /** A big number, such as "27". */
  value: string;
  /** What the number counts. */
  title: string;
  detail: string;
  /** A Button with the "ink" variant. */
  action: ReactNode;
  tone?: Tone;
}

/** The one thing to deal with first, in a block of syrup. */
export function HeroCallout({
  value,
  title,
  detail,
  action,
  tone = 'grenadine',
}: HeroCalloutProps) {
  const id = useId();
  return (
    <section aria-labelledby={id} className={`${tones[tone]} ${onSyrup} ${callout}`}>
      <p className="poster-section tabular-nums [font-size:4.6rem]" aria-hidden="true">
        {value}
      </p>
      <div className="min-w-0 flex-[1_1_260px]">
        <h2 id={id} className="type-body-strong [font-size:1.125rem]">
          <span className="sr-only">{value}</span> {title}
        </h2>
        <p className="font-semibold">{detail}</p>
      </div>
      {action}
    </section>
  );
}
