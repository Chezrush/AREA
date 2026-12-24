import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { AppBar } from './AppBar';

describe('AppBar', () => {
  it('goes back with a named button', async () => {
    const onBack = jest.fn();
    await render(<AppBar onBack={onBack} backLabel="Back" center={<Text>Running</Text>} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Back' }));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Running')).toBeOnTheScreen();
  });

  it('has no button without a way back', async () => {
    await render(<AppBar trailing={<Text>End</Text>} />);
    expect(screen.queryByRole('button')).toBeNull();
  });
});
