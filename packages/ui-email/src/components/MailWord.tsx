import type { ReactNode } from 'react';

/**
 * The words that stand for an icon, for screen readers. Hidden with inline styles: Gmail drops the
 * selectors that a style sheet would need. The plain text email keeps them.
 */
export function MailWord({ children }: { children: ReactNode }) {
  return (
    <span className="a-word" style={{ fontSize: 0, lineHeight: 0, color: 'transparent' }}>
      {children}
    </span>
  );
}
