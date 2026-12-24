import { cleanup, render, screen } from '@testing-library/react';
import { Crown } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { FeatureCard } from './FeatureCard';

afterEach(cleanup);

describe('FeatureCard', () => {
  it('has a heading and a decorative icon', () => {
    const { container } = render(
      <FeatureCard icon={Crown} title="Owner">
        Everything
      </FeatureCard>,
    );
    expect(screen.getByRole('heading', { level: 2, name: 'Owner' })).toBeDefined();
    expect(container.querySelector('svg')?.closest('[aria-hidden="true"]')).not.toBeNull();
  });

  it('can run its title into its text', () => {
    const { container } = render(
      <FeatureCard icon={Crown} title="Owner" layout="inline" separator=":">
        Everything
      </FeatureCard>,
    );
    expect(screen.getByRole('heading', { name: 'Owner' })).toBeDefined();
    expect(container.textContent).toContain(':');
  });
});
