import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Divider } from './Divider';

describe('Divider', () => {
  it('is a separator', async () => {
    await render(<Divider orientation="vertical" />);
    expect(screen.toJSON()).toMatchObject({ props: { role: 'separator' } });
  });

  it('can say what it separates', async () => {
    await render(<Divider label="or" />);
    expect(screen.getByText('or')).toBeOnTheScreen();
  });
});
