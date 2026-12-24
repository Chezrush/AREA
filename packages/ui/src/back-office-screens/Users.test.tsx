import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './Users.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

type Props = { onNavigate?: (href: string) => void };
const show = (props: Props = {}) =>
  render(createElement(stories.Default.render as FC<Props>, props));

describe('Users screen', () => {
  it('filters as one types and clears the filters when nothing is left', async () => {
    show();
    const field = screen.getByRole('searchbox');
    await userEvent.type(field, 'usr_8tn');
    expect(screen.getByText('sarah.cohen@example.com')).toBeDefined();
    await userEvent.clear(field);
    await userEvent.type(field, 'sarah');
    expect(screen.getByText('sarah.cohen@example.com')).toBeDefined();
    expect(screen.queryByText('lea@example.com')).toBeNull();
    await userEvent.type(field, 'zz');
    await userEvent.click(screen.getByRole('button', { name: 'Clear the filters' }));
    expect(screen.getByText('lea@example.com')).toBeDefined();
  });

  it('pages, switches view and saves one', async () => {
    show();
    await userEvent.click(screen.getByRole('button', { name: 'Next page' }));
    expect(screen.getByText('11–14 of 14')).toBeDefined();
    await userEvent.click(screen.getByRole('link', { name: /Disabled/ }));
    expect(screen.getByText('1–2 of 2')).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: 'Save the view' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Name of the view' }), 'Gone');
    const [, confirm] = screen.getAllByRole('button', { name: 'Save the view', hidden: true });
    if (confirm) await userEvent.click(confirm);
    expect(screen.getByRole('link', { name: /Gone/ })).toBeDefined();
  });

  it('opens the record of a row', async () => {
    const onNavigate = vi.fn();
    show({ onNavigate });
    screen.getAllByRole('row')[1]?.focus();
    await userEvent.keyboard('j{Enter}');
    expect(onNavigate).toHaveBeenCalledWith('#/user');
  });
});
