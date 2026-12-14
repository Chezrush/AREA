import { Navigate, Outlet, useLocation } from 'react-router';
import { useSession } from '@/features/auth/useSession';

/** Shows its pages to visitors only: once logged in, the user goes to the page they asked for. */
export function GuestRoute() {
  const { data: user } = useSession();
  const from: unknown = useLocation().state?.from;

  if (user) return <Navigate to={typeof from === 'string' ? from : '/'} replace />;
  return <Outlet />;
}
