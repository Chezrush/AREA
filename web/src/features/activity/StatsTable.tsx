import { type ReactNode, useId } from 'react';
import styles from '@/features/activity/ActivityPage.module.css';

interface StatsTableProps {
  title: string;
  /** Headings of the columns, the one that names the rows first. */
  columns: string[];
  rows: { key: string; name: ReactNode; values: number[] }[];
}

/** A titled table of counts. On a narrow screen it scrolls sideways, with the keyboard too. */
export function StatsTable({ title, columns, rows }: StatsTableProps) {
  const titleId = useId();

  return (
    <>
      <h2 id={titleId} className={styles.heading}>
        {title}
      </h2>
      {/* biome-ignore lint/a11y/noNoninteractiveTabindex: a scrollable area must take focus (WCAG 2.1.1). */}
      <section className={styles.scroll} aria-labelledby={titleId} tabIndex={0}>
        <table className={styles.table} aria-labelledby={titleId}>
          <thead>
            <tr>
              {columns.map((column) => (
                <th key={column} scope="col">
                  {column}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ key, name, values }) => (
              <tr key={key}>
                <th scope="row">{name}</th>
                {values.map((value, index) => (
                  <td key={columns[index + 1]}>{value}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </>
  );
}
