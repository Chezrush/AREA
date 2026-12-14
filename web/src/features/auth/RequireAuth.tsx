import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Navigate, Outlet, useLocation } from 'react-router';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { usePageTitle } from '@/components/usePageTitle';
import { useSession } from '@/features/auth/useSession';

/**
 * Shows its pages to logged-in users only. A visitor logs in, then comes back to the page; after a
 * logout, the page is forgotten, since the next user may not be allowed to see it.
 */
export function RequireAuth() {
  const { t } = useTranslation();
  const { data: user, isError, isFetching, refetch } = useSession();
  const { pathname, search } = useLocation();
  const [wasLoggedIn, setWasLoggedIn] = useState(false);

  if (user && !wasLoggedIn) setWasLoggedIn(true);

  if (user) return <Outlet />;
  if (user === null) {
    const state = wasLoggedIn ? null : { from: pathname + search };
    return <Navigate to="/login" replace state={state} />;
  }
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
