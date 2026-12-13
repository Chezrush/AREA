import { renderHook, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Providers } from '@/app/Providers';
import { fetchMock } from '@/test/fetchMock';
import { useSession } from './useSession';

const user = {
  id: '0193c1de-0000-7000-8000-000000000001',
  email: 'ada@example.com',
  emailConfirmed: true,
  createdAt: '2026-12-13T10:00:00Z',
};

const renderSession = () => renderHook(() => useSession(), { wrapper: Providers }).result;

describe('useSession', () => {
  it('gives the logged-in user', async () => {
    fetchMock.mockImplementation(async () => Response.json(user));
    const session = renderSession();

    await waitFor(() => expect(session.current.data).toEqual(user));
  });

  it('gives null for a visitor, without asking again', async () => {
    fetchMock.mockImplementation(async () =>
      Response.json({ code: 'auth.unauthenticated' }, { status: 401 }),
    );
    const session = renderSession();

    await waitFor(() => expect(session.current.isSuccess).toBe(true));
    expect(session.current.data).toBeNull();
    expect(fetchMock).toHaveBeenCalledOnce();
  });

  it.each([
    ['the server fails', async () => new Response('Bad Gateway', { status: 502 })],
    ['the network is down', async () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('gives an error, not a visitor, when %s', async (_case, answer) => {
    fetchMock.mockImplementation(answer);
    const session = renderSession();

    await waitFor(() => expect(session.current.isError).toBe(true), { timeout: 3000 });
    expect(session.current.data).toBeUndefined();
  });
});
