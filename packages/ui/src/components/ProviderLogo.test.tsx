import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ProviderLogo, providerNames, providers } from './ProviderLogo';
import { ServiceDrop } from './ServiceDrop';

afterEach(cleanup);

describe('ProviderLogo', () => {
  it('has a logo for every provider, named when asked', () => {
    for (const provider of providers) {
      render(<ProviderLogo provider={provider} label={providerNames[provider]} />);
      const logo = screen.getByRole('img', { name: providerNames[provider] });
      expect(logo.getAttribute('src')).toBeTruthy();
    }
  });

  it('takes the place of the letters in a drop', () => {
    const { container } = render(<ServiceDrop mark="Gh" provider="github" />);
    expect(container.querySelector('img')).not.toBeNull();
    expect(container.textContent).toBe('');
  });
});
