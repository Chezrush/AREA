import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Spinner } from './Spinner';

describe('Spinner', () => {
  it('names what is being waited for', async () => {
    await render(<Spinner label="Loading" />);
    expect(screen.getByRole('progressbar', { name: 'Loading' })).toBeOnTheScreen();
  });
});
