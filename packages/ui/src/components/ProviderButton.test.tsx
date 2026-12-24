import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProviderButton } from './ProviderButton';

afterEach(cleanup);

describe('ProviderButton', () => {
  it('is a button or a link named by its label alone', async () => {
    const onPress = vi.fn();
    render(
      <>
        <ProviderButton mark="Go" label="Continue with Google" onPress={onPress} />
        <ProviderButton mark="Ms" label="Continue with Microsoft" href="/ms" />
      </>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Continue with Google' }));
    expect(onPress).toHaveBeenCalledOnce();
    expect(screen.getByRole('link', { name: 'Continue with Microsoft' })).toBeDefined();
  });
});
