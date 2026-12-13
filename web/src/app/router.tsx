import { createBrowserRouter, type RouteObject } from 'react-router';
import { Layout } from '@/components/Layout';
import { HomePage } from '@/features/home/HomePage';
import { NotFoundPage } from '@/features/not-found/NotFoundPage';

/** Route tree of the web client. Exported so tests can mount it in a memory router. */
export const routes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
];

/** Browser router used by the application. */
export const router = createBrowserRouter(routes);
