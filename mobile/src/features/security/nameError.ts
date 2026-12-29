import type { TFunction } from 'i18next';

import { ApiError } from '@/api/ApiError';
import { errorMessage } from '@/i18n/errorMessage';

/** Longest name the server accepts. */
const MAX_NAME = 64;

/** Says why a typed name cannot be sent, if it cannot. */
export function checkName(t: TFunction, name: string): string | undefined {
  if (!name) return errorMessage(t, 'validation.required');
  if ([...name].length > MAX_NAME) return errorMessage(t, 'validation.too_long');
  return undefined;
}

/** Says why the server refused the name, if the refusal is about it. */
export function refusedName(t: TFunction, refusal: unknown): string | undefined {
  if (!(refusal instanceof ApiError)) return undefined;
  const field = refusal.fields.find(({ field }) => field === '/name');
  return field && errorMessage(t, field.code);
}

/** The code to translate of any failed action: of the API, of the phone or of the network. */
export function failureCode(refusal: unknown): string {
  const { code } = (refusal ?? {}) as { code?: unknown };
  return typeof code === 'string' ? code : 'server.unavailable';
}
