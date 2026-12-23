import type { ReactNode } from 'react';
import { Tabs as AriaTabs, Tab, TabList, TabPanel } from 'react-aria-components';
import { Count } from './Count';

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
}

/** Views of one subject, one at a time. */
export function Tabs({ label, items, selected, defaultSelected, onChange }: TabsProps) {
  return (
    <AriaTabs
      {...(selected !== undefined && { selectedKey: selected })}
      // Without a default, React Aria picks the first tab and reports it as a change.
      {...(selected === undefined && { defaultSelectedKey: defaultSelected ?? items[0]?.id ?? '' })}
      {...(onChange && { onSelectionChange: (key) => onChange(String(key)) })}
      className="flex flex-col gap-4 text-ink"
    >
      <TabList aria-label={label} className="flex gap-2 overflow-x-auto border-b border-line">
        {items.map((item) => (
          <Tab
            key={item.id}
            id={item.id}
            {...(item.href !== undefined && { href: item.href })}
            className="flex min-h-target shrink-0 cursor-pointer items-center gap-2 border-b-[3px] border-transparent px-3 type-label text-ink-2 no-underline selected:border-ink selected:text-ink focus-visible:-outline-offset-3 hover:text-ink"
          >
            {item.label}
            {item.count !== undefined && <Count value={item.count} />}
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
