import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { AreaCard, AreaStack } from './AreaCard';

describe('AreaCard', () => {
  it('opens the AREA from its name and shows its content', async () => {
    const onPress = jest.fn();
    await render(
      <AreaCard
        name="Issue triage"
        onPress={onPress}
        chain={<Text>chain</Text>}
        meta="12 min ago"
      />,
    );
    await fireEvent.press(screen.getByRole('link', { name: 'Issue triage' }));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(screen.getByText('12 min ago')).toBeOnTheScreen();
    expect(screen.getByText('chain')).toBeOnTheScreen();
  });

  it('dries its drips when paused', async () => {
    await render(<AreaCard name="Paused one" chain={null} isPaused />);
    expect(screen.queryByTestId('drips', { includeHiddenElements: true })).toBeNull();
  });

  it('keeps them when it needs an action', async () => {
    await render(<AreaCard name="Broken one" chain={null} isPaused needsAction notice="Sign in" />);
    expect(screen.getByTestId('drips', { includeHiddenElements: true })).toBeTruthy();
    expect(screen.getByText('Sign in')).toBeOnTheScreen();
  });

  it('gives no drips to the last block of a stack', async () => {
    await render(
      <AreaStack label="All AREAs">
        <AreaCard key="a" name="First" chain={null} />
        <AreaCard key="b" name="Last" chain={null} />
      </AreaStack>,
    );
    expect(screen.getByLabelText('All AREAs')).toBeTruthy();
    expect(screen.getAllByTestId('drips', { includeHiddenElements: true })).toHaveLength(1);
  });

  it('fades the whole stack when what it shows is old', async () => {
    await render(
      <AreaStack label="Mine" isStale>
        <AreaCard key="a" name="Release" chain={null} />
      </AreaStack>,
    );
    expect(screen.getByLabelText('Mine')).toHaveStyle({ opacity: 0.55 });
  });
});
