import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const avatar = tv({
  base: 'inline-flex shrink-0 items-center justify-center overflow-hidden font-web leading-none font-bold text-cassis',
  variants: {
    color: {
      mandarine: 'bg-mandarine',
      curacao: 'bg-curacao',
      litchi: 'bg-litchi',
      pistache: 'bg-pistache',
      grenadine: 'bg-grenadine',
      orgeat: 'bg-orgeat',
      cassis: 'bg-cassis text-orgeat',
      // Inverts with the theme: the signed-in account.
      ink: 'bg-ink text-ground',
    },
    size: {
      sm: 'size-6 text-[0.75rem]',
      md: 'size-[36px] text-[0.8125rem]',
      lg: 'size-7 text-[1rem]',
      xl: 'size-[80px] text-[1.7rem] font-extrabold',
    },
    shape: { person: 'rounded-full', team: '' },
  },
  compoundVariants: [
    { shape: 'team', size: ['sm', 'md'], class: 'rounded-chip' },
    { shape: 'team', size: 'lg', class: 'rounded-field' },
    { shape: 'team', size: 'xl', class: 'rounded-card' },
  ],
});

/** Props of {@link Avatar}. */
export type AvatarProps = VariantProps<typeof avatar> & {
  /** Shown when there is no image. */
  initials: string;
  src?: string;
  /** Names the avatar. Leave it out when the name is written next to it. */
  label?: string;
};

/** A person or a team, as a picture or initials. */
export function Avatar({
  initials,
  src,
  label,
  color = 'mandarine',
  size = 'md',
  shape = 'person',
}: AvatarProps) {
  const name =
    label === undefined
      ? ({ 'aria-hidden': true } as const)
      : ({ role: 'img', 'aria-label': label } as const);
  return (
    <span {...name} className={avatar({ color, size, shape })}>
      {src === undefined ? initials : <img src={src} alt="" className="size-full object-cover" />}
    </span>
  );
}

/** Several avatars that overlap, for the members of a team. */
export function AvatarStack({ children }: { children: ReactNode }) {
  return (
    <span className="inline-flex -space-x-2 *:shadow-[0_0_0_3px_var(--area-ground)]">
      {children}
    </span>
  );
}
