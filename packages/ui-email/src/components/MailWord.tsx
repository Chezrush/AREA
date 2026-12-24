import type { ReactNode } from 'react';

/**
 * The words that stand for a drawing: shown where the client drops SVG, visually hidden where the
 * drawing is rendered (see the `a-mark` rules of the style sheet). Screen readers always read them.
 */
export function MailWord({ children }: { children: ReactNode }) {
  return <span className="a-word">{children}</span>;
}
