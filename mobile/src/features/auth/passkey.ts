import { Passkey } from 'react-native-passkey';

/*
 * Passkeys of the phone: Credential Manager on Android, AuthenticationServices on iOS. Requests and
 * answers are in the JSON form of WebAuthn, the one the server reads.
 *
 * A browser only lets a site use the passkeys of its own domain. An app has no such guard: the
 * server address is typed by the user, so a hostile server could relay the request of another one.
 * Hence the check that the relying party of a request is the host of the configured server.
 */

/** Why a passkey request did not give a credential; {@link PasskeyError} carries it as a code. */
export type PasskeyFailure =
  | 'cancelled'
  | 'already_here'
  | 'no_passkey'
  | 'unsupported'
  | 'no_provider'
  | 'not_linked'
  | 'failed';

/** A refused or failed passkey request. `code` is translated like an error code of the API. */
export class PasskeyError extends Error {
  readonly code: `passkey.${PasskeyFailure}`;

  constructor(failure: PasskeyFailure) {
    super(`passkey.${failure}`);
    this.code = `passkey.${failure}`;
  }
}

/** The failures of the native module (`error.error`) that have their own message. */
const FAILURES: Record<string, PasskeyFailure> = {
  UserCancelled: 'cancelled',
  Aborted: 'cancelled',
  TimedOut: 'cancelled',
  Interrupted: 'cancelled',
  CredentialAlreadyExists: 'already_here',
  NoCredentials: 'no_passkey',
  NotSupported: 'unsupported',
  NoCreateOption: 'no_provider',
  // Android answers one of these two when the domain does not vouch for the app.
  RequestFailed: 'not_linked',
  BadConfiguration: 'not_linked',
};

/** Whether this phone has passkeys: Android 9 or iOS 15, and later. */
export function canUsePasskeys(): boolean {
  return Passkey.isSupported();
}

/**
 * The domain whose passkeys a server at this address can use, or `null` when it can use none:
 * passkeys need `https` and a domain name, never an IP address or `localhost`.
 */
export function passkeyDomain(address: string | null): string | null {
  const host = /^https:\/\/([a-z0-9.-]+)(?::\d+)?(?:\/|$)/i.exec(address ?? '')?.[1];
  // A last label with a letter rules out IPv4 addresses; IPv6 ones do not match above.
  return host && /\.[a-z0-9-]*[a-z][a-z0-9-]*$/i.test(host) ? host.toLowerCase() : null;
}

/**
 * Asks the phone for a new passkey with the `publicKey` options of the server.
 * Throws a {@link PasskeyError}.
 */
export function createPasskey(
  address: string | null,
  publicKey: object,
): Promise<Record<string, unknown>> {
  const { rp } = publicKey as { rp?: { id?: string } };
  return ask(address, rp?.id, () => Passkey.create(publicKey as never));
}

/**
 * Asks the phone to answer with a passkey the `publicKey` options of the server.
 * Throws a {@link PasskeyError}.
 */
export function askPasskey(
  address: string | null,
  publicKey: object,
): Promise<Record<string, unknown>> {
  const { rpId } = publicKey as { rpId?: string };
  return ask(address, rpId, () => Passkey.get(publicKey as never));
}

/** Closes the passkey sheet of the phone, when the screen that asked for it goes away. */
export function cancelPasskey(): void {
  // iOS 15 cannot dismiss its sheet; the caller ignores a late answer anyway.
  try {
    Passkey.cancel();
  } catch {
    // Nothing to close.
  }
}

async function ask(
  address: string | null,
  relyingParty: string | undefined,
  request: () => Promise<unknown>,
): Promise<Record<string, unknown>> {
  if (!canUsePasskeys()) throw new PasskeyError('unsupported');
  if (!relyingParty || relyingParty !== passkeyDomain(address)) {
    throw new PasskeyError('not_linked');
  }
  try {
    return (await request()) as Record<string, unknown>;
  } catch (error) {
    const name = (error as { error?: string } | null)?.error ?? '';
    throw new PasskeyError(FAILURES[name] ?? 'failed');
  }
}
