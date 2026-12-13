import { vi } from 'vitest';

/** Stands for the server in every test. Each test says what it answers. */
export const fetchMock = vi.fn<typeof fetch>();

/** Answers each `/api/v1/auth/<route>`, and gives the list of the requests received. */
export function answerAuth(routes: Record<string, () => Response>): Request[] {
  const requests: Request[] = [];
  fetchMock.mockImplementation(async (input) => {
    const request = input as Request;
    requests.push(request.clone());
    const route = routes[new URL(request.url).pathname.replace('/api/v1/auth/', '')];
    if (!route) throw new Error(`unexpected call to ${request.url}`);
    return route();
  });
  return requests;
}

/** Answer of the API that refuses a request. */
export const problem = (status: number, code: string, errors?: object[]) => () =>
  Response.json({ type: 'about:blank', title: '', status, code, errors }, { status });

/** Successful answer without a body. */
export const noContent = () => new Response(null, { status: 204 });
