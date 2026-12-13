import { type ApiClient, type ApiClientOptions, createApiClient } from '@area/api-client';

/**
 * Creates the API client for the server address the user configured, such as
 * `http://10.0.2.2:8080`. The API lives under `/api` behind Traefik.
 */
export function createAreaApi(
  serverAddress: string,
  getToken?: ApiClientOptions['getToken'],
): ApiClient {
  const baseUrl = `${serverAddress.replace(/\/+$/, '')}/api`;
  return createApiClient(getToken ? { baseUrl, getToken } : { baseUrl });
}
