/**
 * Completes app.json with what depends on the build.
 *
 * AREA_PASSKEY_DOMAINS, domain names separated by commas, lets the iOS app use the passkeys of
 * these hosts (associated domains). Android needs nothing in the app: only the host vouches for it.
 *
 * @param {{ config: import('expo/config').ExpoConfig }} context - app.json, read by Expo.
 * @returns {import('expo/config').ExpoConfig}
 */
module.exports = ({ config }) => {
  const domains = (process.env.AREA_PASSKEY_DOMAINS ?? '')
    .split(',')
    .map((domain) => domain.trim())
    .filter(Boolean);
  if (domains.length === 0) return config;
  return {
    ...config,
    ios: {
      ...config.ios,
      associatedDomains: domains.map((domain) => `webcredentials:${domain}`),
    },
  };
};
