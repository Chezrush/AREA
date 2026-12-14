import type { Schema } from '@area/api-client';
import { useLocalizedText } from '@/i18n/useLocalizedText';

/**
 * Names an action or a reaction, such as `GitHub · An issue is opened`. Its ids stand for it when
 * the catalogue does not have it any more.
 */
export function useComponentName(services: Schema<'Service'>[]) {
  const localized = useLocalizedText();

  return (kind: 'actions' | 'reactions', serviceId = '', componentId = ''): string => {
    const service = services.find(({ id }) => id === serviceId);
    const component = service?.[kind].find(({ id }) => id === componentId);
    return [
      service ? localized(service.name) : serviceId,
      component ? localized(component.description) : componentId,
    ].join(' · ');
  };
}
