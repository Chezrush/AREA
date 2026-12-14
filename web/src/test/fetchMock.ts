import { vi } from 'vitest';
import { about } from '@/test/fixtures';

/** Stands for the server in every test. Each test says what it answers. */
export const fetchMock = vi.fn<typeof fetch>();

type Routes = Record<string, () => Response>;

/**
 * Answers each route, named `/v1/workflows` or `POST /v1/workflows`, and gives the list of the
 * requests received.
 */
export function answerApi(routes: Routes): Request[] {
  const requests: Request[] = [];
  fetchMock.mockImplementation(async (input) => {
    const request = input as Request;
    requests.push(request.clone());
    const path = new URL(request.url).pathname.replace('/api/', '/');
    const route = routes[`${request.method} ${path}`] ?? routes[path];
    if (!route) throw new Error(`unexpected call to ${request.method} ${request.url}`);
    return route();
  });
  return requests;
}

/**
 * Answers each `/v1/auth/<route>`, and gives the list of the requests received. The page that opens
 * after the login finds no workflow.
 */
export function answerAuth(routes: Routes): Request[] {
  const auth = Object.entries(routes).map(([route, answer]) => [`/v1/auth/${route}`, answer]);
  return answerApi({
    '/v1/workflows': () => Response.json({ items: [] }),
    '/about.json': about([]),
    ...Object.fromEntries(auth),
  });
}

/** Answer of the API that refuses a request. */
export const problem = (status: number, code: string, errors?: object[]) => () =>
  Response.json({ type: 'about:blank', title: '', status, code, errors }, { status });

/** Successful answer without a body. */
export const noContent = () => new Response(null, { status: 204 });
