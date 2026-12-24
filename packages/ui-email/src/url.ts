const ALLOWED = new Set(['http:', 'https:', 'mailto:']);

/**
 * Accepts only absolute web and mail addresses. The error never repeats the address: it may hold
 * a single-use token.
 */
export function safeUrl(value: string): string {
  if (!URL.canParse(value) || !ALLOWED.has(new URL(value).protocol)) {
    throw new Error('A link in an email must be an absolute http, https or mailto address');
  }
  return new URL(value).href;
}
