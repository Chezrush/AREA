import type { Schema } from '@area/api-client';
import { describe, expect, it } from '@jest/globals';

import { brokenService } from './brokenService';

const service = (id: string, type: 'oauth2' | 'none'): Schema<'Service'> => ({
  id,
  name: { en: id, fr: id },
  auth: { type },
  actions: [],
  reactions: [],
});
const connection = (serviceId: string, status: 'connected' | 'needs_reauth') => ({
  id: serviceId,
  serviceId,
  status,
  createdAt: '2026-12-10T10:00:00Z',
});
const services = [
  service('github', 'oauth2'),
  service('discord', 'oauth2'),
  service('timer', 'none'),
];
const used = ['timer', undefined, 'github', 'discord'];

describe('brokenService', () => {
  it('finds a service to connect again', () => {
    const connections = [connection('github', 'connected'), connection('discord', 'needs_reauth')];
    expect(brokenService(used, services, connections)).toBe('discord');
  });

  it('finds a service that was disconnected', () => {
    expect(brokenService(used, services, [connection('discord', 'connected')])).toBe('github');
  });

  it('finds nothing when all are connected, or when the connections are unknown', () => {
    const connections = [connection('github', 'connected'), connection('discord', 'connected')];
    expect(brokenService(used, services, connections)).toBeUndefined();
    expect(brokenService(used, services, undefined)).toBeUndefined();
  });
});
