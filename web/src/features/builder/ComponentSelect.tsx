import type { Schema } from '@area/api-client';
import { Select } from '@/components/Select';
import type { ComponentRef } from '@/features/builder/draft';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface ComponentSelectProps {
  kind: 'actions' | 'reactions';
  services: Schema<'Service'>[];
  label: string;
  placeholder: string;
  error: string | undefined;
  value: ComponentRef | null;
  onChange: (component: ComponentRef) => void;
}

/** List of every action, or of every reaction, of the catalogue, grouped by service. */
export function ComponentSelect({
  kind,
  services,
  label,
  placeholder,
  error,
  value,
  onChange,
}: ComponentSelectProps) {
  const localized = useLocalizedText();
  const groups = services
    .filter((service) => service[kind].length > 0)
    .map((service) => ({
      id: service.id,
      name: localized(service.name),
      options: service[kind].map(({ id, description }) => ({
        id: `${service.id}/${id}`,
        name: localized(description),
      })),
    }));

  return (
    <Select
      isRequired
      label={label}
      placeholder={placeholder}
      error={error}
      groups={groups}
      value={value && `${value.serviceId}/${value.componentId}`}
      onChange={(id) => {
        const [serviceId = '', componentId = ''] = id.split('/');
        onChange({ serviceId, componentId });
      }}
    />
  );
}
