import { ServiceDrop } from './ServiceDrop';

const syrups = ['cassis', 'litchi', 'mandarine'] as const;

/** One entry of a {@link NumberedList}. */
export interface NumberedItem {
  id: string;
  title: string;
  body: string;
}

/** Props of {@link NumberedList}. */
export interface NumberedListProps {
  items: readonly NumberedItem[];
}

/** Steps explained one by one, each with its number in a drop. */
export function NumberedList({ items }: NumberedListProps) {
  return (
    <ol className="flex flex-col gap-4 text-ink">
      {items.map((item, i) => (
        <li key={item.id} className="flex items-start gap-3">
          <ServiceDrop
            mark={String(i + 1)}
            color={syrups[i % syrups.length] ?? 'cassis'}
            size="sm"
          />
          <div className="min-w-0 [overflow-wrap:anywhere]">
            <p className="type-body-strong">{item.title}</p>
            <p className="type-label text-ink-2">{item.body}</p>
          </div>
        </li>
      ))}
    </ol>
  );
}
