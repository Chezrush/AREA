import type { Schema } from '@area/api-client';

import { createAreaApi } from '@/api/client';

/** Version of the `/about.json` shape this app understands. */
export const SUPPORTED_SCHEMA_VERSION = 1;

/** How long the whole check may take before it gives up. */
export const CHECK_TIMEOUT_MS = 5000;

/** Why an address was refused; each reason has its own translated message. */
export type ServerCheckFailure =
  | 'invalid_address'
  | 'unreachable'
  | 'timeout'
  | 'not_area'
  | 'incompatible';

/** Outcome of {@link checkServer}. */
export type ServerCheck =
  | {
      ok: true;
      /** The normalised address, the one to save. */
      address: string;
      /** The server answers but one of its internal services is down (`/health` answered 503). */
      degraded: boolean;
      /** The services of its catalogue. */
      services: Schema<'Service'>[];
    }
  | { ok: false; reason: ServerCheckFailure };

const ADDRESS = /^(https?):\/\/([^\s/?#]+)(\/[^\s?#]*)?$/i;

/**
 * Cleans up an address typed by the user: trims it, assumes `http://` when no scheme is given and
 * drops trailing slashes. Returns `null` when it is not an `http` or `https` address.
 */
export function normalizeAddress(input: string): string | null {
  const trimmed = input.trim();
  const withScheme = /^[a-z][a-z0-9+.-]*:\/\//i.test(trimmed) ? trimmed : `http://${trimmed}`;
  const match = ADDRESS.exec(withScheme);
  if (!match) {
    return null;
  }
  const [, scheme = '', host = '', path = ''] = match;
  return `${scheme.toLowerCase()}://${host}${path.replace(/\/+$/, '')}`;
}

/**
 * Checks that an address points to a running AREA server this app can talk to: `/api/health`
 * answers, and `/api/about.json` has a schema version the app supports.
 */
export async function checkServer(
  input: string,
  timeoutMs = CHECK_TIMEOUT_MS,
): Promise<ServerCheck> {
  const address = normalizeAddress(input);
  if (!address) {
    return { ok: false, reason: 'invalid_address' };
  }

  const api = createAreaApi(address);
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);

  try {
    const health = await api.GET('/health', { signal: controller.signal });
    const report = health.data ?? health.error;
    const status = health.response.status;
    if ((status !== 200 && status !== 503) || typeof report?.status !== 'string') {
      return { ok: false, reason: 'not_area' };
    }

    const about = await api.GET('/about.json', { signal: controller.signal });
    if (!about.data || typeof about.data.schema_version !== 'number') {
      return { ok: false, reason: 'not_area' };
    }
    if (about.data.schema_version !== SUPPORTED_SCHEMA_VERSION) {
      return { ok: false, reason: 'incompatible' };
    }

    return { ok: true, address, degraded: status === 503, services: about.data.services };
  } catch (error) {
    if (controller.signal.aborted) {
      return { ok: false, reason: 'timeout' };
    }
    // A body that is not JSON comes from some other web server, not from a network failure.
    if (error instanceof SyntaxError) {
      return { ok: false, reason: 'not_area' };
    }
    return { ok: false, reason: 'unreachable' };
  } finally {
    clearTimeout(timer);
  }
}
