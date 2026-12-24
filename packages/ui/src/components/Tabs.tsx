import type { ReactNode } from 'react';
import { Tabs as AriaTabs, Tab, TabList, TabPanel } from 'react-aria-components';

/** One tab of {@link Tabs}. */
export type TabItem = { id: string; label: string; count?: number } & (
  | { content: ReactNode; href?: never }
  /** A tab that is a page of its own. */
  | { href: string; content?: never }
);

/** Props of {@link Tabs}. */
export interface TabsProps {
  /** Names the row of tabs. */
  label: string;
  items: readonly TabItem[];
  selected?: string;
  defaultSelected?: string;
  onChange?: (id: string) => void;
  /** "pills" marks the page with the accent and draws no line, as the sections of the Store. */
  variant?: 'line' | 'pills';
}

/** Views of one subject, one at a time. */
export function Tabs({
  label,
  items,
  selected,
  defaultSelected,
  onChange,
  variant = 'line',
}: TabsProps) {
  const isLine = variant === 'line';
  const current = isLine
    ? 'selected:bg-ink selected:text-ground selected:hover:bg-ink selected:hover:text-ground'
    : 'selected:bg-accent selected:text-on-accent selected:hover:bg-accent selected:hover:text-on-accent';
  return (
    <AriaTabs
      {...(selected !== undefined && { selectedKey: selected })}
      // Without a default, React Aria picks the first tab and reports it as a change.
      {...(selected === undefined && { defaultSelectedKey: defaultSelected ?? items[0]?.id ?? '' })}
      {...(onChange && { onSelectionChange: (key) => onChange(String(key)) })}
      className="flex flex-col gap-4 text-ink"
    >
      <TabList
        aria-label={label} // The padding keeps the focus ring inside the scrolling box.
        className={`-mx-[6px] -mt-[6px] flex flex-wrap gap-[6px] px-[6px] pt-[6px] [scrollbar-width:none] ${isLine ? 'border-b border-line pb-3 max-sm:flex-nowrap max-sm:overflow-x-auto' : 'pb-[6px]'}`}
      >
        {items.map((item) => (
          <Tab
            key={item.id}
            id={item.id}
            {...(item.href !== undefined && { href: item.href })}
            className={`flex min-h-[48px] shrink-0 cursor-pointer items-center gap-2 rounded-full px-4 font-web font-semibold whitespace-nowrap text-ink-2 no-underline transition-[transform,scale,background-color,color] duration-state motion-safe:pressed:scale-95 hover:bg-s2 hover:text-ink forced-colors:selected:outline-2 forced-colors:selected:-outline-offset-2 ${current}`}
          >
            {item.label}
            {item.count !== undefined && <span className="tabular-nums">{item.count}</span>}
          </Tab>
        ))}
      </TabList>
      {items.map(
        (item) =>
          item.content !== undefined && (
            <TabPanel key={item.id} id={item.id}>
              {item.content}
            </TabPanel>
          ),
      )}
    </AriaTabs>
  );
}
