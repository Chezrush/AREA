import type { Schema } from '@area/api-client';

/**
 * The first of these services that must be connected, again or for the first time: a workflow that
 * uses it fails until then. Nothing is said while the connections are unknown.
 */
export function brokenService(
  serviceIds: readonly (string | undefined)[],
  services: readonly Schema<'Service'>[],
  connections: readonly Schema<'Connection'>[] | undefined,
): string | undefined {
  if (!connections) return undefined;
  return serviceIds.find((serviceId) => {
    if (serviceId === undefined) return false;
    const own = connections.filter((connection) => connection.serviceId === serviceId);
    if (own.length > 0) return own.every(({ status }) => status === 'needs_reauth');
    return services.find(({ id }) => id === serviceId)?.auth.type === 'oauth2';
  });
}
