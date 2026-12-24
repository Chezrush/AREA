import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const list = tv({
  base: 'grid gap-x-[18px] text-ink',
  variants: {
    layout: {
      columns: 'gap-y-[10px] max-sm:grid-cols-1!',
      // Each name stays close to its value, away from the next one.
      stacked: '[&_dd]:mb-[10px] [&>div:last-child>dd]:mb-0',
    },
    /** Width of the column of the names. */
    labelWidth: {
      sm: 'grid-cols-[minmax(0,7em)_minmax(0,1fr)]',
      md: 'grid-cols-[minmax(0,9em)_minmax(0,1fr)]',
      lg: 'grid-cols-[minmax(0,11em)_minmax(0,1fr)]',
    },
  },
  compoundVariants: [{ layout: 'stacked', class: 'grid-cols-1!' }],
  defaultVariants: { layout: 'columns', labelWidth: 'sm' },
});

/** Props of {@link KeyValue}. */
export type KeyValueProps = VariantProps<typeof list> & {
  rows: readonly { label: string; value: ReactNode }[];
};

/** Facts about one thing, each with its name. */
export function KeyValue({ rows, layout, labelWidth }: KeyValueProps) {
  return (
    <dl className={list({ layout, labelWidth })}>
      {rows.map((row) => (
        <div key={row.label} className="contents">
          <dt className="type-label text-ink-2">{row.label}</dt>
          <dd className="min-w-0 break-words type-body font-semibold">{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}
