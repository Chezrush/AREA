import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { onSyrup, tones } from './tones';

const card = tv({
  base: 'block rounded-[34px] p-5 text-ink',
  variants: {
    variant: {
      surface: 'bg-s1',
      soft: 'bg-s2',
      mandarine: `${tones.mandarine} ${onSyrup}`,
      curacao: `${tones.curacao} ${onSyrup}`,
      litchi: `${tones.litchi} ${onSyrup}`,
      pistache: `${tones.pistache} ${onSyrup}`,
      grenadine: `${tones.grenadine} ${onSyrup}`,
      orgeat: `${tones.orgeat} ${onSyrup}`,
      cassis: `${tones.cassis} ${onSyrup}`,
      outline: 'border border-line',
      alert: 'border-2 border-danger',
    },
    // A syrup card that is a link draws its ring inside itself, where its own ink reads.
    isSyrup: { true: 'focus-visible:-outline-offset-[6px]', false: '' },
    isLink: {
      true: 'cursor-pointer no-underline transition-transform duration-enter ease-ressort motion-safe:hover:-translate-y-[3px] motion-safe:pressed:scale-95',
      false: '',
    },
  },
});

/** Props of {@link Card}. */
export interface CardProps {
  children: ReactNode;
  variant?: VariantProps<typeof card>['variant'];
  /** Makes the whole card a link. It must then hold no other control. */
  href?: string;
}

/** A surface that groups related content. */
export function Card({ children, variant = 'surface', href }: CardProps) {
  const isSyrup = !['surface', 'soft', 'outline', 'alert'].includes(variant);
  return href === undefined ? (
    <div className={card({ variant, isLink: false })}>{children}</div>
  ) : (
    <Link href={href} className={card({ variant, isSyrup, isLink: true })}>
      {children}
    </Link>
  );
}
