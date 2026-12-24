import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './Reviews.stories';

vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const press = (name: string) => userEvent.click(screen.getByRole('button', { name }));

describe('Reviews screen', () => {
  it('edits a step, refuses an empty field, then approves and refuses until nothing waits', async () => {
    render(createElement(stories.Default.render as FC));
    const [edit] = screen.getAllByRole('button', { name: 'Modifier puis approuver' });
    if (edit) await userEvent.click(edit);
    const subject = screen.getByRole('textbox', { name: 'Objet' });
    await userEvent.clear(subject);
    await press('Approuver avec ces changements');
    expect(screen.getByText(/Ce champ ne peut pas être vide/)).toBeDefined();
    await userEvent.type(subject, 'v2.3.9');
    await press('Approuver avec ces changements');
    expect(screen.getByRole('heading', { name: 'En attente · 1' })).toBeDefined();
    await press('Refuser');
    expect(screen.getByRole('heading', { name: 'Rien à valider' })).toBeDefined();
  });
});
