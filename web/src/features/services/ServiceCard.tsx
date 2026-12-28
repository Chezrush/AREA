import type { Schema } from '@area/api-client';
import { PointList, StatusBadge, Text, ServiceCard as UiServiceCard } from '@area/ui';
import { CircleCheck, CircleDashed, Plug } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { ServiceConnection } from '@/features/services/ServiceConnection';
import { ServiceMark } from '@/features/services/ServiceMark';
import { useLocalizedText } from '@/i18n/useLocalizedText';

const badges = {
  connected: { kind: 'ok', icon: CircleCheck },
  needs_reauth: { kind: 'warn', icon: Plug },
  not_connected: { kind: 'neutral', icon: CircleDashed },
  not_needed: { kind: 'neutral', icon: CircleCheck },
} as const;

interface ServiceCardProps {
  service: Schema<'Service'>;
  /** Left out while the connections of the user are not known. */
  connections?: Schema<'Connection'>[] | undefined;
}

/** A service of the catalogue: its connection, its actions and its reactions. */
export function ServiceCard({ service, connections }: ServiceCardProps) {
  const { t } = useTranslation();
  const localized = useLocalizedText();
  const name = localized(service.name);
  const connection = connections?.find(({ serviceId }) => serviceId === service.id);
  const needsAccount = service.auth.type === 'oauth2';
  const status = needsAccount
    ? connections && (connection?.status ?? 'not_connected')
    : 'not_needed';
  const pointsOf = (components: Schema<'Component'>[]) =>
    components.map(({ id, description }) => ({ id, text: localized(description) }));

  return (
    <UiServiceCard
      level={2}
      name={name}
      mark={<ServiceMark serviceId={service.id} name={name} />}
      {...(connection?.accountLabel && {
        account: t('services.account.default', { account: connection.accountLabel }),
      })}
      {...(status && {
        status: <StatusBadge {...badges[status]} label={t(`services.status.${status}`)} />,
      })}
      {...(needsAccount &&
        status &&
        status !== 'not_needed' && {
          actions: <ServiceConnection serviceId={service.id} serviceName={name} status={status} />,
        })}
    >
      {service.description && <Text tone="muted">{localized(service.description)}</Text>}
      {service.actions.length > 0 && (
        <PointList
          titleLevel={3}
          title={t('services.actions.default')}
          points={pointsOf(service.actions)}
        />
      )}
      {service.reactions.length > 0 && (
        <PointList
          titleLevel={3}
          title={t('services.reactions.default')}
          points={pointsOf(service.reactions)}
        />
      )}
    </UiServiceCard>
  );
}
