import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Avatar, AvatarStack } from './Avatar';

describe('Avatar', () => {
  it('is an image when it is named', async () => {
    await render(<Avatar initials="LM" label="Lea Martin" />);
    expect(screen.getByRole('image', { name: 'Lea Martin' })).toBeOnTheScreen();
  });

  it('is hidden when the name is written next to it', async () => {
    await render(
      <AvatarStack>
        <Avatar initials="LM" />
        <Avatar initials="HB" />
      </AvatarStack>,
    );
    expect(screen.queryByText('LM')).toBeNull();
    expect(screen.getByText('HB', { includeHiddenElements: true })).toBeOnTheScreen();
  });
});
