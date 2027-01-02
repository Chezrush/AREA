import { FlowChain, type FlowChainProps } from '@area/ui';
import { serviceMark } from '@/features/services/ServiceMark';
import type { Language } from '@/i18n/i18n';
import type { Service } from './catalogue';

/** The services of a workflow, drawn one after the other. */
export function ServiceChain({
  services,
  language,
  ...look
}: { services: Service[]; language: Language } & Pick<FlowChainProps, 'size' | 'tone'>) {
  const names = services.map(({ name }) => name[language]);
  return (
    <FlowChain
      {...look}
      summary={names.join(' → ')}
      steps={names.map((name, index) => ({
        // A service can appear twice in a workflow.
        id: String(index),
        name,
        ...serviceMark(services[index]?.id ?? '', name),
      }))}
    />
  );
}
