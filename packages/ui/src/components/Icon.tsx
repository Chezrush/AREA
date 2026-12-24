import type { LucideIcon } from 'lucide-react';
import { tv } from 'tailwind-variants';

const icon = tv({
  base: 'shrink-0',
  variants: { size: { sm: 'size-4', md: 'size-[1.25rem]' } },
});

/** Props of {@link Icon}. */
export interface IconProps {
  /** A Lucide icon, the only icon family of the product. */
  icon: LucideIcon;
  size?: 'sm' | 'md';
  /** Read by assistive technologies. Without it the icon is decorative and hidden from them. */
  label?: string;
}

/** An icon that takes the colour of the text around it. */
export function Icon({ icon: Glyph, size = 'md', label }: IconProps) {
  const className = icon({ size });
  return label === undefined ? (
    <Glyph aria-hidden="true" className={className} />
  ) : (
    <Glyph role="img" aria-label={label} className={className} />
  );
}
