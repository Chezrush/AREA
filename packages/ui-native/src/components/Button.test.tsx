import { palette } from '@area/ui-tokens';
import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Linking, Text } from 'react-native';
import { ThemeProvider } from '../theme';
import { Button } from './Button';
import { InkContext } from './ink';

describe('Button', () => {
  it('is a named button that answers a press', async () => {
    const onPress = jest.fn();
    await render(<Button label="Save" onPress={onPress} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Save' }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('ignores presses while disabled', async () => {
    const onPress = jest.fn();
    await render(<Button label="Save" isDisabled onPress={onPress} />);
    const button = screen.getByRole('button', { name: 'Save' });
    await fireEvent.press(button);
    expect(button).toBeDisabled();
    expect(onPress).not.toHaveBeenCalled();
  });

  it('is busy and announces the wait while pending', async () => {
    const onPress = jest.fn();
    await render(<Button label="Save" isPending pendingLabel="Sending" onPress={onPress} />);
    const button = screen.getByRole('button', { name: 'Save' });
    await fireEvent.press(button);
    expect(button).toBeBusy();
    expect(button.props.accessibilityValue).toEqual({ text: 'Sending' });
    // Drawn, but no second stop for a screen reader.
    expect(screen.queryByLabelText('Sending')).toBeNull();
    expect(screen.getByLabelText('Sending', { includeHiddenElements: true })).toBeOnTheScreen();
    expect(onPress).not.toHaveBeenCalled();
  });

  it('opens its address as a link', async () => {
    const open = jest.spyOn(Linking, 'openURL').mockImplementation(() => Promise.resolve());
    await render(<Button label="Docs" href="https://example.org" />);
    await fireEvent.press(screen.getByRole('link', { name: 'Docs' }));
    expect(open).toHaveBeenCalledWith('https://example.org');
    open.mockRestore();
  });

  it('stays cassis on a syrup, whatever the theme', async () => {
    await render(
      <ThemeProvider scheme="dark">
        <InkContext.Provider value={palette.cassis}>
          <Button variant="ink" label="Reconnect" />
        </InkContext.Provider>
      </ThemeProvider>,
    );
    expect(screen.getByText('Reconnect')).toHaveStyle({ color: palette.orgeat });
  });

  it('says its detail after its name', async () => {
    await render(<Button label="Follow live" detail="step 4 of 6" />);
    expect(screen.getByRole('button', { name: 'Follow live, step 4 of 6' })).toBeOnTheScreen();
  });

  it('keeps the cassis pill in the dark theme', async () => {
    await render(
      <ThemeProvider scheme="dark">
        <Button label="Reconnect" variant="cassis" />
      </ThemeProvider>,
    );
    expect(screen.getByText('Reconnect')).toHaveStyle({ color: palette.orgeat });
  });

  it('keeps its name with a mark before it', async () => {
    await render(<Button label="Continue" leading={<Text>Go</Text>} />);
    expect(screen.getByRole('button', { name: 'Continue' })).toBeOnTheScreen();
  });

  it('is read with its longer name when it has one', async () => {
    await render(<Button label="Delete" aria-label="Delete My phone" />);
    expect(screen.getByRole('button', { name: 'Delete My phone' })).toBeOnTheScreen();
    expect(screen.getByText('Delete')).toBeOnTheScreen();
  });
});
