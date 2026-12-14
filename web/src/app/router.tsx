import { createBrowserRouter, type RouteObject } from 'react-router';
import { Layout } from '@/components/Layout';
import { ConfirmEmailPage } from '@/features/auth/ConfirmEmailPage';
import { GuestRoute } from '@/features/auth/GuestRoute';
import { LoginPage } from '@/features/auth/LoginPage';
import { RegisterPage } from '@/features/auth/RegisterPage';
import { RequireAuth } from '@/features/auth/RequireAuth';
import { BuilderPage } from '@/features/builder/BuilderPage';
import { HomePage } from '@/features/home/HomePage';
import { NotFoundPage } from '@/features/not-found/NotFoundPage';
import { ServicesPage } from '@/features/services/ServicesPage';

/** Route tree of the web client. Exported so tests can mount it in a memory router. */
export const routes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      {
        element: <RequireAuth />,
        children: [
          { index: true, element: <HomePage /> },
          { path: 'services', element: <ServicesPage /> },
          { path: 'workflows/new', element: <BuilderPage /> },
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
      { path: '*', element: <NotFoundPage /> },
    ],
  },
];

/** Browser router used by the application. */
export const router = createBrowserRouter(routes);
