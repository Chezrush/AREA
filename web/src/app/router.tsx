import { createBrowserRouter, Navigate, type RouteObject } from 'react-router';
import { AppLayout } from '@/components/AppLayout';
import { Layout } from '@/components/Layout';
import { ActivityPage } from '@/features/activity/ActivityPage';
import { ConfirmEmailPage } from '@/features/auth/ConfirmEmailPage';
import { ForgotPasswordPage } from '@/features/auth/ForgotPasswordPage';
import { GuestRoute } from '@/features/auth/GuestRoute';
import { LoginPage } from '@/features/auth/LoginPage';
import { RegisterPage } from '@/features/auth/RegisterPage';
import { RequireAuth } from '@/features/auth/RequireAuth';
import { ResetPasswordPage } from '@/features/auth/ResetPasswordPage';
import { BuilderPage } from '@/features/builder/BuilderPage';
import { NotFoundPage } from '@/features/not-found/NotFoundPage';
import { RunsPage } from '@/features/runs/RunsPage';
import { SecurityPage } from '@/features/security/SecurityPage';
import { ServicesPage } from '@/features/services/ServicesPage';
import { WorkflowsPage } from '@/features/workflows/WorkflowsPage';

/** Route tree of the web client. Exported so tests can mount it in a memory router. */
export const routes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      {
        element: <AppLayout />,
        children: [
          {
            element: <RequireAuth />,
            children: [
              { index: true, element: <Navigate to="/workflows" replace /> },
              { path: 'activity', element: <ActivityPage /> },
              { path: 'services', element: <ServicesPage /> },
              { path: 'settings/security', element: <SecurityPage /> },
              { path: 'workflows', element: <WorkflowsPage /> },
              { path: 'workflows/new', element: <BuilderPage /> },
              { path: 'workflows/:workflowId/runs', element: <RunsPage /> },
            ],
          },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
      {
        element: <GuestRoute />,
        children: [
          { path: 'login', element: <LoginPage /> },
          { path: 'register', element: <RegisterPage /> },
        ],
      },
      { path: 'confirm-email', element: <ConfirmEmailPage /> },
      { path: 'forgot-password', element: <ForgotPasswordPage /> },
      { path: 'reset-password', element: <ResetPasswordPage /> },
    ],
  },
];

/** Browser router used by the application. */
export const router = createBrowserRouter(routes);
