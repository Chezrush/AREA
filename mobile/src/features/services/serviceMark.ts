import { type FlowStep, providers } from '@area/ui-native';

/** How a service is drawn: its official logo if the library has it, else its first letters. */
export function serviceMark(serviceId: string, name: string): Omit<FlowStep, 'id'> {
  const provider = providers.find((known) => known === serviceId);
  return { mark: name.slice(0, 2), ...(provider && { provider }) };
}
