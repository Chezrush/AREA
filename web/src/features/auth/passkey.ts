/** Whether this browser can answer a passkey request given in its JSON form. */
export function canUsePasskeys(): boolean {
  return typeof globalThis.PublicKeyCredential?.parseRequestOptionsFromJSON === 'function';
}

/**
 * Asks the browser for a passkey with the `publicKey` options of the server, and returns its answer
 * in the JSON form that the server reads. Rejects with a `DOMException` when the user cancels, the
 * time runs out or no passkey of the list is at hand. Aborting `signal` closes the request.
 */
export async function askPasskey(
  publicKey: object,
  signal: AbortSignal,
): Promise<Record<string, unknown>> {
  const credential = await navigator.credentials.get({
    signal,
    publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(
      publicKey as PublicKeyCredentialRequestOptionsJSON,
    ),
  });
  if (!credential) throw new DOMException('No passkey was chosen.', 'NotAllowedError');
  return (credential as PublicKeyCredential).toJSON() as unknown as Record<string, unknown>;
}

/** Whether this browser can make a passkey from options given in their JSON form. */
export function canCreatePasskeys(): boolean {
  return typeof globalThis.PublicKeyCredential?.parseCreationOptionsFromJSON === 'function';
}

/**
 * Asks the browser for a new passkey with the `publicKey` options of the server, and returns it in
 * the JSON form that the server reads. Rejects with a `DOMException` when the user cancels, the time
 * runs out, or the authenticator already holds a passkey of the account (`InvalidStateError`).
 * Aborting `signal` closes the request.
 */
export async function createPasskey(
  publicKey: object,
  signal: AbortSignal,
): Promise<Record<string, unknown>> {
  const credential = await navigator.credentials.create({
    signal,
    publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(
      publicKey as PublicKeyCredentialCreationOptionsJSON,
    ),
  });
  if (!credential) throw new DOMException('No passkey was made.', 'NotAllowedError');
  return (credential as PublicKeyCredential).toJSON() as unknown as Record<string, unknown>;
}
