import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { EnvBadge } from './EnvBadge';

afterEach(cleanup);

describe('EnvBadge', () => {
  it('writes the name of the environment', () => {
    render(<EnvBadge env="staging" label="Staging" />);
    expect(screen.getByText('Staging')).toBeDefined();
  });
});
