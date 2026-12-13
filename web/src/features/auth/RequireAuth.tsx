import { useTranslation } from 'react-i18next';
import { Navigate, Outlet, useLocation } from 'react-router';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { usePageTitle } from '@/components/usePageTitle';
import { useSession } from '@/features/auth/useSession';

/** Shows its pages to logged-in users only: a visitor logs in first, then comes back. */
export function RequireAuth() {
  const { t } = useTranslation();
  const { data: user, isError, isFetching, refetch } = useSession();
  const { pathname, search } = useLocation();

  if (user) return <Outlet />;
  if (user === null) return <Navigate to="/login" replace state={{ from: pathname + search }} />;
  if (isError) return <SessionError isRetrying={isFetching} onRetry={refetch} />;
  return <p role="status">{t('session.loading.default')}</p>;
}

interface SessionErrorProps {
  isRetrying: boolean;
  onRetry: () => void;
}

/** Says that the server did not answer, instead of taking the user for a visitor. */
function SessionError({ isRetrying, onRetry }: SessionErrorProps) {
  const { t } = useTranslation();
  usePageTitle(t('session.error.default'));

  return (
    <>
      <h1 tabIndex={-1}>{t('session.error.default')}</h1>
      <Alert>{t('errors.server.unavailable')}</Alert>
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
