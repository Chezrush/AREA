import type { ReactNode } from 'react';

/** Props of {@link ServiceState}. */
export interface ServiceStateProps {
  /** A ServiceDrop. */
  drop: ReactNode;
  /** The name of the service. */
  name: string;
  /** A StatusBadge: where it stands for this service. */
  status: ReactNode;
}

/** One service and its state in a small pill, such as each access being revoked. */
export function ServiceState({ drop, name, status }: ServiceStateProps) {
  return (
    <span className="inline-flex min-h-[34px] items-center gap-2 rounded-chip bg-s2 py-[2px] pr-1 pl-[6px] type-label text-ink">
      {/* The drop is smaller here than any size of its own. */}
      <span className="flex *:[--r:11px]">{drop}</span>
      {name}
      {status}
    </span>
  );
}
