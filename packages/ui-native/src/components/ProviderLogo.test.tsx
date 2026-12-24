import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { ProviderLogo, providerNames, providers } from './ProviderLogo';

describe('ProviderLogo', () => {
  it('has a logo for every provider, named when asked', async () => {
    for (const provider of providers) {
      await render(<ProviderLogo provider={provider} label={providerNames[provider]} />);
      expect(screen.getByRole('image', { name: providerNames[provider] })).toBeTruthy();
    }
  });
});
