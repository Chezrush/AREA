import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Platform, Text } from 'react-native';
import { AppBar } from './AppBar';
import { Icon } from './Icon';
import { InkContext } from './ink';

jest.mock('./Icon', () => ({ Icon: jest.fn(() => null) }));

describe('AppBar', () => {
  it('goes back with a named button', async () => {
    const onBack = jest.fn();
    await render(<AppBar onBack={onBack} backLabel="Back" center={<Text>Running</Text>} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Back' }));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Running')).toBeOnTheScreen();
  });

  it('draws the bare arrow of Android in the ink of the colour behind it', async () => {
    jest.replaceProperty(Platform, 'OS', 'android');
    await render(
      <InkContext.Provider value="#123456">
        <AppBar onBack={() => {}} backLabel="Back" />
      </InkContext.Provider>,
    );
    expect(jest.mocked(Icon).mock.lastCall?.[0]).toMatchObject({ color: '#123456' });
  });

  it('has no button without a way back', async () => {
    await render(<AppBar trailing={<Text>End</Text>} />);
    expect(screen.queryByRole('button')).toBeNull();
  });
});
