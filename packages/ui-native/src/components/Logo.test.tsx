import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Logo } from './Logo';

describe('Logo', () => {
  it('is an image named after the product', async () => {
    await render(<Logo variant="mark" />);
    expect(screen.getByRole('image', { name: 'AREA' })).toBeOnTheScreen();
  });

  it('draws the icon of the application', async () => {
    await render(<Logo variant="app" />);
    expect(screen.getByRole('image', { name: 'AREA' })).toBeOnTheScreen();
  });
});
