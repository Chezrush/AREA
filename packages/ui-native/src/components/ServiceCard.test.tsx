import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { CircleCheck, Unplug } from 'lucide-react-native';
import { Text } from 'react-native';
import { ThemeProvider } from '../theme';
import { ServiceCard } from './ServiceCard';

const twitch = { name: 'Twitch', account: 'lea_live', mark: 'Tw' };
const hidden = { includeHiddenElements: true };

describe('ServiceCard', () => {
  it('asks to reconnect and says why it failed', async () => {
    await render(
      <ServiceCard
        {...twitch}
        state="attention"
        status={{ icon: Unplug, label: 'To reconnect' }}
        message="Access was removed."
        action={<Text>Reconnect</Text>}
        error="The sign-in was refused."
      />,
    );
    expect(screen.getByText('To reconnect')).toBeOnTheScreen();
    expect(screen.getByText('Reconnect')).toBeOnTheScreen();
    expect(screen.getByRole('alert')).toBeTruthy();
    expect(screen.queryByTestId('sparks', hidden)).toBeNull();
  });

  it('celebrates a fresh connection, without sparks when motion is reduced', async () => {
    const card = (
      <ServiceCard
        {...twitch}
        state="connected"
        status={{ icon: CircleCheck, label: 'Connected' }}
        message="All good."
        isFresh
      />
    );
    const view = await render(<ThemeProvider isMotionReduced={false}>{card}</ThemeProvider>);
    expect(screen.getByTestId('sparks', hidden)).toBeTruthy();
    await view.rerender(<ThemeProvider isMotionReduced>{card}</ThemeProvider>);
    expect(screen.queryByTestId('sparks', hidden)).toBeNull();
    expect(screen.getByText('All good.')).toBeOnTheScreen();
  });
});
