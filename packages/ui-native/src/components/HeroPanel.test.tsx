import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { HeroPanel } from './HeroPanel';

describe('HeroPanel', () => {
  it('shows its header and its panel', async () => {
    await render(
      <HeroPanel color="mandarine" header={<Text>Top</Text>}>
        <Text>Below</Text>
      </HeroPanel>,
    );
    expect(screen.getByText('Top')).toBeOnTheScreen();
    expect(screen.getByText('Below')).toBeOnTheScreen();
  });
});
