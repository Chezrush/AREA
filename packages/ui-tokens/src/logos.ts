/** The providers whose official logo the libraries carry, in logos/ (see logos/SOURCES.md). */
export const providers = [
  'google',
  'discord',
  'spotify',
  'github',
  'twitch',
  'microsoft',
  'gmail',
] as const;

export type Provider = (typeof providers)[number];

/** The names as their owners write them. */
export const providerNames: Record<Provider, string> = {
  google: 'Google',
  discord: 'Discord',
  spotify: 'Spotify',
  github: 'GitHub',
  twitch: 'Twitch',
  microsoft: 'Microsoft',
  gmail: 'Gmail',
};
