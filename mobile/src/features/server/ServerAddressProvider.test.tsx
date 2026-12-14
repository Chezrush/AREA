import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';

import {
  ServerAddressProvider,
  type ServerAddressState,
  useServerAddress,
} from './ServerAddressProvider';
import { loadServerAddress, saveServerAddress } from './serverAddressStore';

jest.mock('./serverAddressStore', () => ({
  loadServerAddress: jest.fn(),
  saveServerAddress: jest.fn(async () => {}),
}));

let state: ServerAddressState | undefined;

function Probe() {
  state = useServerAddress();
  return <Text>{state.ready ? (state.address ?? 'none') : 'loading'}</Text>;
}

async function renderProvider() {
  await render(
    <ServerAddressProvider>
      <Probe />
    </ServerAddressProvider>,
  );
}

describe('ServerAddressProvider', () => {
  beforeEach(() => {
    jest.mocked(saveServerAddress).mockClear();
  });

  it('starts with the address saved on the phone', async () => {
    jest.mocked(loadServerAddress).mockResolvedValue('http://10.0.2.2:8080');
    await renderProvider();

    expect(await screen.findByText('http://10.0.2.2:8080')).toBeTruthy();
  });

  it('has no address on first launch', async () => {
    jest.mocked(loadServerAddress).mockResolvedValue(null);
    await renderProvider();

    expect(await screen.findByText('none')).toBeTruthy();
  });

  it('treats an unreadable store like a first launch', async () => {
    jest.mocked(loadServerAddress).mockRejectedValue(new Error('keystore unavailable'));
    await renderProvider();

    expect(await screen.findByText('none')).toBeTruthy();
  });

  it('saves a new address and makes it the current one', async () => {
    jest.mocked(loadServerAddress).mockResolvedValue(null);
    await renderProvider();
    await screen.findByText('none');

    await act(() => state?.setAddress('http://192.168.1.20:8080') ?? Promise.resolve());

    expect(saveServerAddress).toHaveBeenCalledWith('http://192.168.1.20:8080');
    expect(screen.getByText('http://192.168.1.20:8080')).toBeTruthy();
  });
});
