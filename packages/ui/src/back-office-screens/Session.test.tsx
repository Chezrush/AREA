import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './Session.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

describe('Session screen', () => {
  it('blocks a run, closes what is sensitive and ends', async () => {
    render(createElement(stories.Default.render as FC));
    await userEvent.click(
      screen.getAllByRole('link', { name: /Release published/ })[0] as HTMLElement,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Run again' }));
    expect(screen.getByText(/nothing was run again/)).toBeDefined();
    await userEvent.click(screen.getAllByRole('link', { name: /Settings/ })[0] as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Delete my account' }));
    await userEvent.click(screen.getByRole('button', { name: 'I understand' }));
    await userEvent.click(screen.getByRole('button', { name: 'End' }));
    expect(screen.getByRole('heading', { name: 'Session ended' })).toBeDefined();
  });
});
