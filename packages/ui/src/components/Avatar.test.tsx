import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Avatar, AvatarStack } from './Avatar';

afterEach(cleanup);

describe('Avatar', () => {
  it('is decorative without a label', () => {
    render(<Avatar initials="VA" />);
    expect(screen.getByText('VA').getAttribute('aria-hidden')).toBe('true');
  });

  it('stacks several avatars', () => {
    render(
      <AvatarStack>
        <Avatar initials="VA" />
        <Avatar initials="GA" />
      </AvatarStack>,
    );
    expect(screen.getByText('VA').parentElement).toBe(screen.getByText('GA').parentElement);
  });

  it('is an image named by its label, with a picture or initials', () => {
    const { container } = render(<Avatar initials="VA" src="/me.png" label="Val" />);
    expect(screen.getByRole('img', { name: 'Val' })).toBeDefined();
    expect(container.querySelector('img')?.getAttribute('src')).toBe('/me.png');
    expect(screen.queryByText('VA')).toBeNull();
  });
});
