import { theme } from '@area/ui-tokens';
import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { InkContext } from './ink';
import { Text } from './Text';

describe('Text', () => {
  it('takes the colour of its tone', async () => {
    await render(<Text tone="danger">Wrong</Text>);
    expect(screen.getByText('Wrong')).toHaveStyle({ color: theme.light.danger });
  });

  it('takes the ink of the surface it is written on', async () => {
    await render(
      <InkContext.Provider value="#123456">
        <Text>Written</Text>
      </InkContext.Provider>,
    );
    expect(screen.getByText('Written')).toHaveStyle({ color: '#123456' });
  });

  it('can be centred', async () => {
    await render(<Text isCentered>Under a button</Text>);
    expect(screen.getByText('Under a button')).toHaveStyle({ textAlign: 'center' });
  });
});
