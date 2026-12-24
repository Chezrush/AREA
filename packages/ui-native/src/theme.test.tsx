import { theme } from '@area/ui-tokens';
import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { ThemeProvider, useTheme } from './theme';

function Probe() {
  const { colors } = useTheme();
  return <Text>{colors.ground}</Text>;
}

describe('ThemeProvider', () => {
  it('gives the colours of the asked scheme', async () => {
    await render(
      <ThemeProvider scheme="dark">
        <Probe />
      </ThemeProvider>,
    );
    expect(screen.getByText(theme.dark.ground)).toBeOnTheScreen();
  });
});
