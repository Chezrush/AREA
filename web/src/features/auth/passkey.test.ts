import { afterEach, describe, expect, it, vi } from 'vitest';
import { askPasskey, canCreatePasskeys, canUsePasskeys, createPasskey } from './passkey';

/** A browser with WebAuthn, which marks what went through its JSON helpers. */
function browser(credentials: Partial<CredentialsContainer>) {
  const parse = (json: object) => ({ parsed: json });
  vi.stubGlobal('PublicKeyCredential', {
    parseCreationOptionsFromJSON: parse,
    parseRequestOptionsFromJSON: parse,
  });
  Object.defineProperty(navigator, 'credentials', { configurable: true, value: credentials });
}

const answer = { toJSON: () => ({ id: 'abc' }) } as unknown as Credential;
const signal = new AbortController().signal;

afterEach(() => {
  vi.stubGlobal('PublicKeyCredential', undefined);
});

describe.each([
  ['createPasskey', 'create', createPasskey],
  ['askPasskey', 'get', askPasskey],
] as const)('%s', (_, call, ask) => {
  it('converts the options of the server and the answer of the browser', async () => {
    const request = vi.fn(async () => answer);
    browser({ [call]: request });

    await expect(ask({ challenge: 'abc' }, signal)).resolves.toEqual({ id: 'abc' });

    expect(request).toHaveBeenCalledWith({ signal, publicKey: { parsed: { challenge: 'abc' } } });
  });

  it('takes an empty answer for a cancelled request', async () => {
    browser({ [call]: async () => null });

    await expect(ask({}, signal)).rejects.toMatchObject({ name: 'NotAllowedError' });
  });
});

describe('support of passkeys', () => {
  it('needs the JSON helpers of the browser', () => {
    expect([canUsePasskeys(), canCreatePasskeys()]).toEqual([false, false]);

    browser({});

    expect([canUsePasskeys(), canCreatePasskeys()]).toEqual([true, true]);
  });
});
