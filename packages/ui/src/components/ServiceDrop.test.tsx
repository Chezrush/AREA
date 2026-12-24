import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ServiceDrop } from './ServiceDrop';

afterEach(cleanup);

describe('ServiceDrop', () => {
  it('is hidden from assistive technologies', () => {
    render(<ServiceDrop mark="Gm" />);
    expect(screen.getByText('Gm').getAttribute('aria-hidden')).toBe('true');
  });
});
