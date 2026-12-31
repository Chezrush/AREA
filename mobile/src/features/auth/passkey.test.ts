import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { Passkey } from 'react-native-passkey';

import { askPasskey, cancelPasskey, createPasskey, passkeyDomain } from './passkey';

jest.mock('react-native-passkey', () => ({
  Passkey: { isSupported: jest.fn(), create: jest.fn(), get: jest.fn(), cancel: jest.fn() },
}));

const SERVER = 'https://area.example';
const creation = { rp: { id: 'area.example' }, challenge: 'abc' };
const request = { rpId: 'area.example', challenge: 'abc' };

describe('passkeys of the phone', () => {
  beforeEach(() => {
    jest.mocked(Passkey.isSupported).mockReset().mockReturnValue(true);
    jest.mocked(Passkey.create).mockReset();
    jest.mocked(Passkey.get).mockReset();
  });

  it.each([
    ['https://area.example', 'area.example'],
    ['https://Staging.Area.example:8443/base', 'staging.area.example'],
    ['http://area.example', null],
    ['https://192.168.1.20', null],
    ['https://localhost', null],
    ['https://[::1]', null],
    ['https://user@area.example', null],
    [null, null],
  ])('takes the domain of %s to be %s', (address, domain) => {
    expect(passkeyDomain(address)).toBe(domain);
  });

  it('passes the options of the server to the phone and returns its answers', async () => {
    jest.mocked(Passkey.create).mockResolvedValue({ id: 'new' } as never);
    jest.mocked(Passkey.get).mockResolvedValue({ id: 'used' } as never);

    await expect(createPasskey(SERVER, creation)).resolves.toEqual({ id: 'new' });
    await expect(askPasskey(SERVER, request)).resolves.toEqual({ id: 'used' });

    expect(Passkey.create).toHaveBeenCalledWith(creation as never);
    expect(Passkey.get).toHaveBeenCalledWith(request as never);
  });

  // A hostile server could relay the request of another one, whose passkeys the app may use.
  it.each(['https://evil.example', 'https://area.example.evil.example', 'http://area.example'])(
    'refuses a request for another domain than that of %s',
    async (address) => {
      await expect(askPasskey(address, request)).rejects.toMatchObject({
        code: 'passkey.not_linked',
      });
      await expect(createPasskey(address, creation)).rejects.toMatchObject({
        code: 'passkey.not_linked',
      });
      expect(Passkey.get).not.toHaveBeenCalled();
      expect(Passkey.create).not.toHaveBeenCalled();
    },
  );

  it('does not ask a phone without passkeys', async () => {
    jest.mocked(Passkey.isSupported).mockReturnValue(false);

    await expect(askPasskey(SERVER, request)).rejects.toMatchObject({
      code: 'passkey.unsupported',
    });
    expect(Passkey.get).not.toHaveBeenCalled();
  });

  it.each([
    ['UserCancelled', 'passkey.cancelled'],
    ['CredentialAlreadyExists', 'passkey.already_here'],
    ['NoCredentials', 'passkey.no_passkey'],
    ['NoCreateOption', 'passkey.no_provider'],
    ['RequestFailed', 'passkey.not_linked'],
    ['Native error', 'passkey.failed'],
  ])('names the failure %s', async (error, code) => {
    jest.mocked(Passkey.get).mockRejectedValue({ error });

    await expect(askPasskey(SERVER, request)).rejects.toMatchObject({ code });
  });

  it('cancels quietly on a phone that cannot', () => {
    jest.mocked(Passkey.cancel).mockImplementation(() => {
      throw new Error('not linked');
    });

    expect(cancelPasskey).not.toThrow();
  });
});
