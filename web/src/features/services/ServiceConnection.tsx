import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import styles from '@/features/services/ServiceConnection.module.css';
import { useStartConnection } from '@/features/services/useStartConnection';
import { errorMessage } from '@/i18n/errorMessage';

interface ServiceConnectionProps {
  serviceId: string;
  serviceName: string;
  connection?: Schema<'Connection'> | undefined;
}

/** State of the connection to a service, as text, and the button to connect or to change account. */
export function ServiceConnection({ serviceId, serviceName, connection }: ServiceConnectionProps) {
  const { t } = useTranslation();
  const start = useStartConnection();
  const status = connection?.status ?? 'not_connected';

  return (
    <div className={styles.connection}>
      <p className={styles.status}>
        {t(`services.status.${status}`)}
        {connection?.accountLabel &&
          ` · ${t('services.account.default', { account: connection.accountLabel })}`}
      </p>
      {start.isError && <Alert>{errorMessage(t, start.error.message)}</Alert>}
      <Button
        variant={status === 'connected' ? 'secondary' : 'primary'}
        isPending={start.isPending}
        pendingLabel={t('services.connect.pending', { service: serviceName })}
        onPress={() => start.mutate(serviceId)}
      >
        {t(`services.connect.${status}`, { service: serviceName })}
      </Button>
    </div>
  );
}
