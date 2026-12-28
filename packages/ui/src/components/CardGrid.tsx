import { Children, isValidElement, type ReactNode } from 'react';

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
  /** Makes the cards a list of this name. Each card then needs a key. */
  label?: string;
}

/** Cards in as many equal columns as the page can hold. */
export function CardGrid({ children, size = 'md', label }: CardGridProps) {
  const className = `grid gap-4 ${columns[size]}`;
  if (label === undefined) return <div className={className}>{children}</div>;
  return (
    <ul aria-label={label} className={className}>
      {Children.toArray(children)
        .filter(isValidElement)
        .map((card) => (
          <li key={card.key} className="grid min-w-0">
            {card}
          </li>
        ))}
    </ul>
  );
}
