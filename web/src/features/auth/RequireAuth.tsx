import { PageHeader } from '@area/ui';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Navigate, Outlet, useLocation } from 'react-router';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { useSession } from '@/features/auth/useSession';
import { PendingRecoveryCodes } from '@/features/security/PendingRecoveryCodes';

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

  if (user) {
    return (
      <>
        <Outlet />
        <PendingRecoveryCodes />
      </>
    );
  }
  if (user === null) {
    const state = wasLoggedIn ? null : { from: pathname + search };
    return <Navigate to="/login" replace state={state} />;
  }
  if (isError) return <SessionError isRetrying={isFetching} onRetry={refetch} />;
  return <Loading>{t('session.loading.default')}</Loading>;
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
      <PageHeader title={t('session.error.default')} size="page" />
      <RetryAlert isRetrying={isRetrying} onRetry={onRetry}>
        {t('errors.server.unavailable')}
      </RetryAlert>
    </>
  );
}
