import type { Provider } from '@area/ui-tokens/logos';
import { type DropColor, ServiceDrop } from './ServiceDrop';

/** Props of {@link ServiceStack}. */
export interface ServiceStackProps {
  /** The names of the services, such as "Gmail and Discord": the drops are only marks. */
  label: string;
  services: readonly { id: string; mark: string; color?: DropColor; provider?: Provider }[];
}

/** The services of one record, overlapping, in a cell or a row. */
export function ServiceStack({ label, services }: ServiceStackProps) {
  return (
    <span role="img" aria-label={label} className="inline-flex items-center">
      {services.map((service) => (
        <span key={service.id} className="flex not-first:-ml-[10px]">
          <ServiceDrop
            mark={service.mark}
            size="sm"
            {...(service.provider && { provider: service.provider })}
            {...(service.color && { color: service.color })}
          />
        </span>
      ))}
    </span>
  );
}
