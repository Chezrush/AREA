import type { TFunction } from 'i18next';

// Shape of the codes in the API contract (schema ErrorCode): "<domain>.<name>".
const ERROR_CODE = /^[a-z0-9_]+\.[a-z0-9_]+$/;

/**
 * Text to show for an error code of the API, in the current language. The first text that exists
 * wins: the one written for the field, then the general one of the code, then a generic message,
 * so a code this client does not know yet never reaches the user.
 *
 * @param t - Translation function of the component, so the text follows language changes.
 * @param code - Error code of the API, such as `validation.too_short`.
 * @param field - Form field the error is about, such as `password`.
 */
export function errorMessage(t: TFunction, code: string, field?: 'email' | 'password'): string {
  const keys = ['errors.unknown.default'];
  if (ERROR_CODE.test(code)) {
    keys.unshift(`errors.${code}`);
    if (field) keys.unshift(`fields.${field}.${code.split('.')[1]}`);
  }
  // Typed keys cannot describe a code known only at run time. The last key always exists.
  return (t as (keys: string[]) => string)(keys);
}
