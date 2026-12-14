import type { TFunction } from 'i18next';

/** Shown by the errors about a reference that is badly written. */
const REFERENCE = '{{ trigger.title }}';
const ERROR_CODE = /^[a-z0-9_]+\.[a-z0-9_]+$/;

/**
 * Translates an error code of the API: the text of the field first, then the general one, then a
 * generic message for an unknown code.
 */
export function errorMessage(t: TFunction, code: string, field?: 'email' | 'password'): string {
  const keys = ['errors.unknown.default'];
  if (ERROR_CODE.test(code)) {
    keys.unshift(`errors.${code}`);
    if (field) keys.unshift(`fields.${field}.${code.split('.')[1]}`);
  }
  return (t as (keys: string[], values: object) => string)(keys, { example: REFERENCE });
}
