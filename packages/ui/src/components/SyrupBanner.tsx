import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';
import { onSyrup, type Tone, tones } from './tones';

const banner = tv({
  slots: {
    root: onSyrup,
    layout: 'flex flex-wrap items-center gap-x-6 gap-y-[18px]',
    body: 'flex min-w-0 flex-col items-start',
    title: 'font-poster font-black tracking-[-0.022em] wrap-anywhere [font-stretch:64%]',
    text: 'font-semibold',
  },
  variants: {
    size: {
      strip: { root: 'rounded-[34px] px-[18px] py-[14px]', body: 'flex-1', title: 'text-[1.5rem]' },
      row: {
        root: 'rounded-block px-[28px] py-[26px]',
        body: 'flex-[1_1_360px]',
        title: 'text-[2.4rem] leading-[0.9]',
      },
      hero: {
        root: 'rounded-[52px] p-[clamp(26px,4vw,48px)]',
        layout: 'justify-between gap-x-[40px] gap-y-[30px]',
        body: 'flex-[1_1_420px] gap-[18px]',
        title:
          'text-[length:clamp(3rem,8vw,8.4rem)] leading-[0.84] max-sm:text-[length:clamp(1.75rem,8.6vw,2.5rem)]',
        text: 'max-w-[38ch] text-[1.25rem] leading-[1.4]',
      },
    },
  },
});

/** Props of {@link SyrupBanner}. */
export interface SyrupBannerProps {
  tone: Tone;
  size?: VariantProps<typeof banner>['size'];
  /** Before the text, such as a ServiceDrop. */
  leading?: ReactNode;
  /** A word above the title. */
  overline?: string;
  title?: string;
  /** Level of the title, 2 by default. */
  level?: 2 | 3;
  text?: string;
  /** Buttons and badges. */
  actions?: ReactNode;
  /** After the text, such as a FlowChain or a count. */
  aside?: ReactNode;
}

/** A block of syrup that calls for attention: a feature, a broken connection or a promise. */
export function SyrupBanner({
  tone,
  size = 'row',
  leading,
  overline,
  title,
  level = 2,
  text,
  actions,
  aside,
}: SyrupBannerProps) {
  const slots = banner({ size });
  const Tag = `h${level}` as const;
  return (
    <section data-area-block="" className={`${tones[tone]} ${slots.root()}`}>
      <div className={slots.layout()}>
        {leading}
        <div className={slots.body()}>
          {overline !== undefined && <p className="type-label font-bold">{overline}</p>}
          {title !== undefined && <Tag className={slots.title()}>{title}</Tag>}
          {text !== undefined && <p className={slots.text()}>{text}</p>}
          {actions !== undefined && size === 'hero' && (
            <div className="flex flex-wrap items-center gap-3">{actions}</div>
          )}
        </div>
        {/* A large illustration shrinks with the phone instead of pushing the text away. */}
        {aside !== undefined && (
          <div className={size === 'hero' ? 'max-sm:[zoom:0.55]' : ''}>{aside}</div>
        )}
        {actions !== undefined && size !== 'hero' && (
          <div className="flex flex-wrap items-center gap-3">{actions}</div>
        )}
      </div>
    </section>
  );
}
