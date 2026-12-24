import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { HeroCallout } from './HeroCallout';

afterEach(cleanup);

describe('HeroCallout', () => {
  it('reads the number with what it counts', () => {
    render(<HeroCallout value="27" title="failures" detail="No retry." action={null} />);
    expect(screen.getByRole('region', { name: '27 failures' })).toBeDefined();
  });

  it('gives its links and focus ring the ink of the syrup', () => {
    render(<HeroCallout value="1" title="failure" detail="." action={null} />);
    expect(screen.getByRole('region').className).toContain('[--area-ink:var(--tone-ink)]');
  });
});
