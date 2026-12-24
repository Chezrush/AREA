import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './Overview.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const show = (onNavigate: (href: string) => void) =>
  render(
    createElement(stories.Default.render as FC<{ onNavigate: typeof onNavigate }>, { onNavigate }),
  );

describe('Overview screen', () => {
  it('searches from the keyboard and opens a result', async () => {
    const onNavigate = vi.fn();
    show(onNavigate);
    await userEvent.keyboard('{Control>}k{/Control}');
    const palette = screen.getByRole('dialog', { name: 'Search' });
    await userEvent.keyboard('lea');
    expect(within(palette).getByRole('menuitem', { name: /^Léa Martin/ })).toBeDefined();
    expect(within(palette).queryByRole('menuitem', { name: /Sarah Cohen/ })).toBeNull();
    await userEvent.keyboard('{Enter}');
    expect(onNavigate).toHaveBeenCalledWith('#/user');
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('offers the actions alone after ">" and says when nothing matches', async () => {
    show(() => {});
    await userEvent.keyboard('{Meta>}k{/Meta}');
    await userEvent.keyboard('>');
    expect(screen.queryByRole('group', { name: 'Screens' })).toBeNull();
    expect(screen.getByRole('menuitem', { name: /Disable the account/ })).toBeDefined();
    await userEvent.keyboard('zzq');
    expect(screen.getByText('Nothing matches ">zzq"')).toBeDefined();
  });

  it('goes to a screen with G then a letter', async () => {
    const onNavigate = vi.fn();
    show(onNavigate);
    await userEvent.keyboard('gu');
    expect(onNavigate).toHaveBeenCalledWith('#/users');
  });
});
