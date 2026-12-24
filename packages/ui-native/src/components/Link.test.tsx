import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { ArrowLeft } from 'lucide-react-native';
import { Linking, Text } from 'react-native';
import { Link } from './Link';

const legalText = 'Legal';
const termsText = 'Terms';
describe('Link', () => {
  it('opens its address and says that it leaves the app', async () => {
    const open = jest.spyOn(Linking, 'openURL').mockImplementation(() => Promise.resolve());
    await render(
      <Link href="https://example.org" external newTabLabel="opens in the browser">
        {termsText}
      </Link>,
    );
    const link = screen.getByRole('link', { name: 'Terms' });
    expect(link.props.accessibilityHint).toBe('opens in the browser');
    await fireEvent.press(link);
    expect(open).toHaveBeenCalledWith('https://example.org');
    open.mockRestore();
  });

  it('lets the app take the press', async () => {
    const onPress = jest.fn();
    await render(
      <Link href="/legal" onPress={onPress}>
        {legalText}
      </Link>,
    );
    await fireEvent.press(screen.getByRole('link', { name: 'Legal' }));
    expect(onPress).toHaveBeenCalled();
  });

  it('keeps its name with an icon before the words', async () => {
    await render(
      <Link href="https://example.com" icon={ArrowLeft}>
        {termsText}
      </Link>,
    );
    expect(screen.getByRole('link', { name: 'Terms' })).toBeOnTheScreen();
  });

  it('stays in its sentence when inline', async () => {
    const onPress = jest.fn();
    await render(
      <Text>
        <Link href="/legal" onPress={onPress} isInline>
          {legalText}
        </Link>
      </Text>,
    );
    await fireEvent.press(screen.getByRole('link', { name: 'Legal' }));
    expect(onPress).toHaveBeenCalled();
  });
});
