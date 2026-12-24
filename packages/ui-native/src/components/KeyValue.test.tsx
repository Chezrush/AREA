import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { KeyValue } from './KeyValue';

describe('KeyValue', () => {
  it('shows each name with its value', async () => {
    await render(
      <KeyValue
        layout="stacked"
        rows={[
          { label: 'To', value: 'a@b.fr' },
          { label: 'State', value: <Text>Sent</Text> },
        ]}
      />,
    );
    for (const words of ['To', 'a@b.fr', 'State', 'Sent']) {
      expect(screen.getByText(words)).toBeOnTheScreen();
    }
  });
});
