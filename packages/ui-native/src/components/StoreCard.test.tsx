import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { StoreCard } from './StoreCard';

describe('StoreCard', () => {
  it('is one button when it is a tile', async () => {
    const onPress = jest.fn();
    await render(
      <StoreCard
        color="litchi"
        title="Share your song"
        subtitle="Spotify and Discord"
        illustration={null}
        onPress={onPress}
      />,
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Share your song, Spotify and Discord' }),
    );
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('keeps its own action when put forward', async () => {
    await render(
      <StoreCard
        color="curacao"
        title="Never miss a live"
        subtitle="Twitch and Discord"
        badge={{ label: 'Featured' }}
        illustration={null}
        action={<Text>See it</Text>}
      />,
    );
    expect(screen.getByRole('header', { name: 'Never miss a live' })).toBeOnTheScreen();
    expect(screen.getByText('Featured')).toBeOnTheScreen();
    expect(screen.getByText('See it')).toBeOnTheScreen();
    expect(screen.queryByRole('button')).toBeNull();
  });
});
