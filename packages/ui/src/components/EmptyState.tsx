import type { ReactNode } from 'react';
import { Heading, type HeadingProps } from './Heading';
import { Text } from './Text';

/** Props of {@link EmptyState}. */
export interface EmptyStateProps {
  title: string;
  /** What to do next. */
  body: string;
  action?: ReactNode;
  /** Decorative drawing above the title. */
  illustration?: ReactNode;
  /** Level of the title in the page, 2 by default. */
  level?: HeadingProps['level'];
}

/** What a list shows when it has nothing. */
export function EmptyState({ title, body, action, illustration, level = 2 }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-start gap-4 p-7 text-ink">
      {illustration !== undefined && <div aria-hidden="true">{illustration}</div>}
      <Heading level={level} size="title">
        {title}
      </Heading>
      <Text tone="muted">{body}</Text>
      {action}
    </div>
  );
}
