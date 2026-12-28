import type { Schema } from '@area/api-client';
import { ServiceDrop } from '@area/ui';
import { Plus } from 'lucide-react';
import type { Step } from '@/features/builder/draft';
import { ServiceMark } from '@/features/services/ServiceMark';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface StepMarkProps {
  services: Schema<'Service'>[];
  step: Step;
}

/** The mark of the service that a step uses, or a plus while nothing is chosen. */
export function StepMark({ services, step }: StepMarkProps) {
  const localized = useLocalizedText();
  const service = services.find(({ id }) => id === step.component?.serviceId);

  if (!service) return <ServiceDrop mark="" icon={Plus} />;
  return <ServiceMark serviceId={service.id} name={localized(service.name)} size="md" />;
}
