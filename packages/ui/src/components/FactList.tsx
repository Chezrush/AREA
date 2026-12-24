import type { LucideIcon } from 'lucide-react';
import { Icon } from './Icon';

/** One thing that will happen. */
export interface Fact {
  icon: LucideIcon;
  text: string;
}

/** Props of {@link FactList}. */
export interface FactListProps {
  facts: readonly Fact[];
}

/** What an action will do, one line each, such as before a confirmation. */
export function FactList({ facts }: FactListProps) {
  return (
    <ul className="flex flex-col gap-2 font-semibold">
      {facts.map((fact) => (
        <li key={fact.text} className="flex gap-[10px]">
          <span className="flex pt-[2px]">
            <Icon icon={fact.icon} />
          </span>
          <span className="min-w-0 [overflow-wrap:anywhere]">{fact.text}</span>
        </li>
      ))}
    </ul>
  );
}
