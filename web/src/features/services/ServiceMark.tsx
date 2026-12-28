import { type FlowStep, providers, ServiceDrop, type ServiceDropProps } from '@area/ui';

/** How a service is drawn: its official logo if the library has it, else its first letters. */
export function serviceMark(serviceId: string, name: string): Omit<FlowStep, 'id'> {
  const provider = providers.find((known) => known === serviceId);
  return { mark: name.slice(0, 2), ...(provider && { provider }) };
}

interface ServiceMarkProps {
  serviceId: string;
  name: string;
  size?: ServiceDropProps['size'];
}

/** The mark of a service. It is decorative: its name is written next to it. */
export function ServiceMark({ serviceId, name, size = 'lg' }: ServiceMarkProps) {
  return <ServiceDrop {...serviceMark(serviceId, name)} size={size} />;
}
