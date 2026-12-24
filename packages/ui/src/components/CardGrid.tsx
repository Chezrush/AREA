import type { ReactNode } from 'react';

const columns = {
  sm: 'grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))]',
  md: 'grid-cols-[repeat(auto-fill,minmax(min(100%,320px),1fr))]',
  lg: 'grid-cols-[repeat(auto-fill,minmax(min(100%,420px),1fr))]',
};

/** Props of {@link CardGrid}. */
export interface CardGridProps {
  children: ReactNode;
  /** Narrowest width of a card before the row wraps. */
  size?: keyof typeof columns;
}

/** Cards in as many equal columns as the page can hold. */
export function CardGrid({ children, size = 'md' }: CardGridProps) {
  return <div className={`grid gap-4 ${columns[size]}`}>{children}</div>;
}
