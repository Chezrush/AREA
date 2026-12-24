import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { PosterTitle } from './PosterTitle';

afterEach(cleanup);

describe('PosterTitle', () => {
  it('is a heading read as one sentence, whatever its lines and letters', () => {
    render(<PosterTitle level={2}>{'Too many\ntries'}</PosterTitle>);
    const title = screen.getByRole('heading', { level: 2 });
    expect(title.querySelector('.sr-only')?.textContent).toBe('Too many tries');
    expect(
      title.querySelector('[aria-hidden="true"]')?.querySelectorAll('[data-letter]'),
    ).toHaveLength(12);
  });

  it('can be written in the muted colour', () => {
    render(<PosterTitle tone="muted">When this happens</PosterTitle>);
    expect(screen.getByRole('heading').className).toContain('text-ink-2');
  });

  it('lets a word wider than the line break', () => {
    render(<PosterTitle>Synchronisation</PosterTitle>);
    expect(screen.getByRole('heading').innerHTML).not.toContain('whitespace-nowrap');
  });
});
