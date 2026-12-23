import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const list = tv({
  base: 'grid gap-x-5 gap-y-2 text-ink',
  variants: {
    layout: {
      columns: 'grid-cols-[minmax(0,max-content)_minmax(0,1fr)]',
      stacked: 'grid-cols-1',
    },
  },
});

/** Props of {@link KeyValue}. */
export type KeyValueProps = VariantProps<typeof list> & {
  rows: readonly { label: string; value: ReactNode }[];
};

/** Facts about one thing, each with its name. */
export function KeyValue({ rows, layout = 'columns' }: KeyValueProps) {
  return (
    <dl className={list({ layout })}>
      {rows.map((row) => (
        <div key={row.label} className="contents">
          <dt className="type-label text-ink-2">{row.label}</dt>
          <dd className="min-w-0 break-words type-body">{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}
