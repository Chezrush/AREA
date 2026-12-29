import { afterEach, describe, expect, it } from '@jest/globals';

const configure = require('../app.config.js') as (context: { config: object }) => {
  ios?: object;
};
const config = { name: 'AREA', ios: { supportsTablet: true } };

describe('app configuration', () => {
  afterEach(() => {
    delete process.env.AREA_PASSKEY_DOMAINS;
  });

  it('asks for no associated domain without the build variable', () => {
    expect(configure({ config })).toEqual(config);
  });

  it('associates the iOS app with the domains of the build variable', () => {
    process.env.AREA_PASSKEY_DOMAINS = 'area.example, staging.area.example';

    expect(configure({ config }).ios).toEqual({
      supportsTablet: true,
      associatedDomains: ['webcredentials:area.example', 'webcredentials:staging.area.example'],
    });
  });
});
