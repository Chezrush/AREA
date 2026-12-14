import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';

interface RetryAlertProps {
  children: string;
  isRetrying: boolean;
  onRetry: () => void;
}

/** Says that something could not be loaded, with a button to try again. */
export function RetryAlert({ children, isRetrying, onRetry }: RetryAlertProps) {
  const { t } = useTranslation();

  return (
    <>
      <Alert>{children}</Alert>
      <p>
        <Button
          isPending={isRetrying}
          pendingLabel={t('session.retry.pending')}
          onPress={() => onRetry()}
        >
          {t('session.retry.default')}
        </Button>
      </p>
    </>
  );
}
