import { describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { useSession } from './SessionProvider';
import { useForgetOnSignOut } from './useForgetOnSignOut';

jest.mock('./SessionProvider', () => ({ useSession: jest.fn() }));

const signedIn = (value: boolean) =>
  jest.mocked(useSession).mockReturnValue({ signedIn: value } as ReturnType<typeof useSession>);

describe('useForgetOnSignOut', () => {
  it('empties the cache when the session ends, and only then', async () => {
    const client = new QueryClient({
      defaultOptions: { queries: { gcTime: Number.POSITIVE_INFINITY } },
    });
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    client.setQueryData(['me'], 'ada');
    signedIn(false);
    const hook = await renderHook(useForgetOnSignOut, { wrapper });
    signedIn(true);
    await hook.rerender(undefined);
    expect(client.getQueryData(['me'])).toBe('ada');

    signedIn(false);
    await hook.rerender(undefined);

    expect(client.getQueryData(['me'])).toBeUndefined();
  });
});
