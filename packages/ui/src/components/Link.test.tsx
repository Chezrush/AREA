import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Link } from './Link';

afterEach(cleanup);

describe('Link', () => {
  it('stays in the same tab by default', () => {
    render(<Link href="/services">Services</Link>);
    expect(screen.getByRole('link', { name: 'Services' }).hasAttribute('target')).toBe(false);
  });

  it('says that it opens a new tab', () => {
    render(
      <Link href="https://example.com" external newTabLabel="new tab">
        Docs
      </Link>,
    );
    const link = screen.getByRole('link', { name: /Docs.*new tab/ });
    expect(link.getAttribute('target')).toBe('_blank');
    expect(link.getAttribute('rel')).toBe('noreferrer');
  });

  it('keeps the height of the sentence it is in', () => {
    render(
      <Link href="/terms" isInline>
        Terms
      </Link>,
    );
    expect(screen.getByRole('link', { name: 'Terms' }).className).not.toContain('min-h-target');
  });
});
