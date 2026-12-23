import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const avatar = tv({
  base: 'inline-flex shrink-0 items-center justify-center overflow-hidden text-cassis',
  variants: {
    color: {
      mandarine: 'bg-mandarine',
      curacao: 'bg-curacao',
      litchi: 'bg-litchi',
      pistache: 'bg-pistache',
      grenadine: 'bg-grenadine',
    },
    size: {
      sm: 'size-5 type-caption',
      md: 'size-6 type-label',
      lg: 'size-7 type-body-strong',
    },
    shape: { person: 'rounded-full', team: 'rounded-chip' },
  },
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
  return <span className="inline-flex -space-x-1">{children}</span>;
}
