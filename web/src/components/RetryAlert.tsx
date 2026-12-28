import { Button, FormMessage } from '@area/ui';
import { RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface RetryAlertProps {
  children: string;
  isRetrying: boolean;
  onRetry: () => void;
}

/** Says that something could not be loaded, with a button to try again. */
export function RetryAlert({ children, isRetrying, onRetry }: RetryAlertProps) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col items-start gap-3">
      <FormMessage>{children}</FormMessage>
      {/* Outside the alert: a change of the button would make it read again. */}
      <Button
        size="sm"
        icon={RefreshCw}
        label={t('session.retry.default')}
        isPending={isRetrying}
        pendingLabel={t('session.retry.pending')}
        onPress={() => onRetry()}
      />
    </div>
  );
}
