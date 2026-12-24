import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { FormMessage } from './FormMessage';

const wrongPasswordText = 'Wrong password.';
const doneText = 'Done.';

describe('FormMessage', () => {
  it('is an alert for an error and not for a success', async () => {
    await render(<FormMessage>{wrongPasswordText}</FormMessage>);
    expect(screen.getByRole('alert', { name: 'Wrong password.' })).toBeOnTheScreen();
    await screen.rerender(<FormMessage kind="success">{doneText}</FormMessage>);
    expect(screen.queryByRole('alert')).toBeNull();
  });
});
