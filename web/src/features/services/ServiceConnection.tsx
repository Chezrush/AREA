import type { Schema } from '@area/api-client';
import { Button, FormMessage } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { useStartConnection } from '@/features/services/useStartConnection';
import { errorMessage } from '@/i18n/errorMessage';

interface ServiceConnectionProps {
  serviceId: string;
  serviceName: string;
  status: Schema<'Connection'>['status'] | 'not_connected';
}

/** Button to connect a service or to change its account. */
export function ServiceConnection({ serviceId, serviceName, status }: ServiceConnectionProps) {
  const { t } = useTranslation();
  const start = useStartConnection();

  return (
    <>
      {start.isError && <FormMessage>{errorMessage(t, start.error.message)}</FormMessage>}
      <Button
        size="sm"
        variant={status === 'connected' ? 'soft' : 'primary'}
        label={t(`services.connect.${status}`, { service: serviceName })}
        isPending={start.isPending}
        pendingLabel={t('services.connect.pending', { service: serviceName })}
        onPress={() => start.mutate(serviceId)}
      />
    </>
  );
}
