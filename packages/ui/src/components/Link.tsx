import { ExternalLink } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link as AriaLink } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Link}. */
export type LinkProps = { href: string; children: ReactNode } & (
  | { external?: false; newTabLabel?: string }
  | {
      /** Opens in a new tab. */
      external: boolean;
      /** Read after the link text, such as "new tab". */
      newTabLabel: string;
    }
);

/** A navigation that stands on its own, such as in a list or under a form. */
export function Link({ href, children, external, newTabLabel }: LinkProps) {
  return (
    <AriaLink
      href={href}
      {...(external && { target: '_blank', rel: 'noreferrer' })}
      className="inline-flex min-h-target items-center gap-1 text-ink underline decoration-1 decoration-edge underline-offset-4 type-label hover:decoration-2 hover:decoration-current"
    >
      {children}
      {external && (
        <>
          <Icon icon={ExternalLink} size="sm" />
          <span className="sr-only">{newTabLabel}</span>
        </>
      )}
    </AriaLink>
  );
}
