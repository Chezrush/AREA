import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './SignIn.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

describe('SignIn screen', () => {
  it('counts the wrong passwords, then asks for the code and enters', async () => {
    const onNavigate = vi.fn();
    render(
      createElement(stories.Default.render as unknown as FC<{ onNavigate: typeof onNavigate }>, {
        onNavigate,
      }),
    );
    const password = screen.getByLabelText('Password');
    await userEvent.type(password, 'wrong{Enter}');
    expect(screen.getByText(/4 attempts left/)).toBeDefined();
    await userEvent.clear(password);
    await userEvent.type(password, 'right one{Enter}');
    expect(screen.getByRole('heading', { name: 'Verification' })).toBeDefined();
    await userEvent.click(screen.getAllByRole('textbox')[0] as HTMLElement);
    await userEvent.keyboard('482913');
    await userEvent.click(screen.getByRole('button', { name: 'Verify' }));
    expect(onNavigate).toHaveBeenCalledWith('#/overview');
  });
});
