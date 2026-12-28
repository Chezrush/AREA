import type { Schema } from '@area/api-client';
import { Select } from '@area/ui';
import { useTranslation } from 'react-i18next';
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
  const { t } = useTranslation();
  const localized = useLocalizedText();
  const groups = services
    .filter((service) => service[kind].length > 0)
    .map((service) => ({
      id: service.id,
      label: localized(service.name),
      options: service[kind].map(({ id, description }) => ({
        id: `${service.id}/${id}`,
        label: localized(description),
      })),
    }));

  return (
    <Select
      isRequired
      requiredLabel={t('select.required.default')}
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
