import { ExternalLink, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link as AriaLink } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Link}. */
export type LinkProps = {
  href: string;
  children: ReactNode;
  /** Before the text, such as an arrow for a way back. */
  icon?: LucideIcon;
  /** Inside a sentence: it takes the size and the line of the text around it. */
  isInline?: boolean;
} & (
  | { external?: false; newTabLabel?: string }
  | {
      /** Opens in a new tab. */
      external: boolean;
      /** Read after the link text, such as "new tab". */
      newTabLabel: string;
    }
);

/** A navigation that stands on its own, such as in a list or under a form. */
export function Link({ href, children, icon, isInline, external, newTabLabel }: LinkProps) {
  // In a sentence the icon stays on the line of the words.
  const glyph = (of: LucideIcon) =>
    isInline ? (
      <span className="mx-[2px] inline-block align-text-bottom">
        <Icon icon={of} size="sm" />
      </span>
    ) : (
      <Icon icon={of} size="sm" />
    );
  return (
    <AriaLink
      href={href}
      {...(external && { target: '_blank', rel: 'noreferrer' })}
      className={`text-ink underline decoration-1 decoration-edge underline-offset-4 hover:decoration-2 hover:decoration-current ${
        isInline ? '' : 'inline-flex min-h-target items-center gap-1 type-label'
      }`}
    >
      {icon && glyph(icon)}
      {children}
      {external && (
        <>
          {glyph(ExternalLink)}
          <span className="sr-only">{newTabLabel}</span>
        </>
      )}
    </AriaLink>
  );
}
