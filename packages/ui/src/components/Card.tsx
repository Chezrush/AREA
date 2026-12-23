import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';

const card = tv({
  base: 'block rounded-card p-5 text-ink',
  variants: {
    variant: {
      surface: 'bg-surface',
      soft: 'bg-s2',
      mandarine: 'bg-mandarine text-cassis',
      curacao: 'bg-curacao text-cassis',
      litchi: 'bg-litchi text-cassis',
      pistache: 'bg-pistache text-cassis',
    },
    isLink: {
      true: 'cursor-pointer no-underline transition duration-state ease-spring hover:-translate-y-[3px] hover:shadow-float pressed:scale-95 motion-reduce:hover:translate-y-0',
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
  return href === undefined ? (
    <div className={card({ variant, isLink: false })}>{children}</div>
  ) : (
    <Link href={href} className={card({ variant, isLink: true })}>
      {children}
    </Link>
  );
}
