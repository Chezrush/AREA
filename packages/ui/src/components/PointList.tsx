import { Check, type LucideIcon, X } from 'lucide-react';
import { useId } from 'react';
import { Icon } from './Icon';

/** One line of a {@link PointList}. */
export interface Point {
  id: string;
  text: string;
  /** A tick or a cross of its own, when the list mixes what is and is not. */
  marker?: 'check' | 'cross';
  /** A drawing of what the line is about, instead of a tick or a cross. */
  icon?: LucideIcon;
  /** Read before a ticked or crossed line, such as "Not included". */
  markerLabel?: string;
}

/** Props of {@link PointList}. */
export interface PointListProps {
  /** Above the list, such as "What AREA can do". */
  title?: string;
  /** Makes the title a heading of this level. */
  titleLevel?: 3 | 4;
  points: readonly Point[];
}

/** Short lines of facts, such as permissions or what a file holds. */
export function PointList({ title, titleLevel, points }: PointListProps) {
  const Title = titleLevel === undefined ? 'p' : (`h${titleLevel}` as const);
  const id = useId();
  return (
    <div className="min-w-0">
      {title !== undefined && (
        <Title id={id} className="mb-2 type-caption text-ink-2">
          {title}
        </Title>
      )}
      <ul
        {...(title !== undefined && { 'aria-labelledby': id })}
        className="flex flex-col gap-[6px] type-body font-medium"
      >
        {points.map(({ id: key, text, marker, markerLabel, icon }) => (
          <li key={key} className="flex items-start gap-[10px]">
            {(marker !== undefined || icon !== undefined) && (
              <span className="flex pt-[2px]">
                <Icon icon={icon ?? (marker === 'check' ? Check : X)} size="sm" />
              </span>
            )}
            <span className="min-w-0 [overflow-wrap:anywhere]">
              {markerLabel !== undefined && <span className="sr-only">{markerLabel} </span>}
              {text}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
