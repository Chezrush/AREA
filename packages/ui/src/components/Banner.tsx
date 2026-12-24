import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';
import { onSyrup, tones } from './tones';

const banner = tv({
  base: 'flex flex-wrap items-center gap-x-3 gap-y-2',
  variants: {
    tone: {
      /** A note about what the reader may do. */
      surface: 'rounded-[18px] bg-s1 px-4 py-3 font-medium text-ink',
      /** A rule that applies to the action being taken. */
      outline: 'rounded-[20px] border-2 border-orgeat bg-s2 px-[14px] py-3 font-semibold text-ink',
      /** The strips that users of the product see. */
      mandarine: `rounded-[16px] ${tones.mandarine} ${onSyrup} px-[14px] py-[11px] text-[0.9375rem] leading-[1.35] font-medium max-sm:text-[0.875rem]`,
      curacao: `rounded-[16px] ${tones.curacao} ${onSyrup} px-[14px] py-[11px] text-[0.9375rem] leading-[1.35] font-medium max-sm:text-[0.875rem]`,
      /** A state of the whole product. */
      grenadine: `rounded-[22px] ${tones.grenadine} ${onSyrup} py-3 pr-3 pl-[18px] font-semibold`,
    },
  },
});

/** Props of {@link Banner}. */
export type BannerProps = VariantProps<typeof banner> & {
  icon: LucideIcon;
  /** Written in bold before the text. */
  title?: string;
  children: ReactNode;
  actions?: ReactNode;
  /** The banner appeared while the page was open: it is announced. */
  isLive?: boolean;
};

/** One sentence that applies to the whole page. */
export function Banner({
  icon,
  title,
  children,
  actions,
  tone = 'surface',
  isLive = false,
}: BannerProps) {
  return (
    <div {...(isLive && { role: 'status' })} className={banner({ tone })}>
      <div className="flex min-w-0 flex-1 basis-[240px] items-start gap-[10px]">
        <span className="flex pt-[2px]">
          <Icon icon={icon} />
        </span>
        <p className="min-w-0">
          {title !== undefined && <strong className="font-bold">{title} </strong>}
          {children}
        </p>
      </div>
      {actions}
    </div>
  );
}
