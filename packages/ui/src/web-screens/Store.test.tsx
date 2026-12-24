import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './Store.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

type Props = {
  initialPlace?: { tab: 'sources' } | { template: string; isInstalling?: boolean };
};
const show = (props: Props = {}) =>
  render(createElement(stories.Default.render as FC<Props>, props));
const press = (role: 'button' | 'link' | 'tab', name: string | RegExp) =>
  userEvent.click(screen.getByRole(role, { name }));

describe('Store screen', () => {
  it('searches, opens a model, links the missing service and installs it', async () => {
    show();
    await userEvent.type(screen.getByRole('searchbox'), 'Notion');
    expect(screen.getByRole('heading', { name: 'Aucun modèle pour « Notion »' })).toBeDefined();
    await userEvent.clear(screen.getByRole('searchbox'));
    await press('link', 'Voir le modèle');
    await press('button', 'Installer');
    expect(screen.getByRole('alert').textContent).toContain('Twitch n’est pas connecté');
    await press('button', 'Reconnecter Twitch');
    expect(screen.queryByRole('alert')).toBeNull();
    await press('button', 'Installer');
    expect(screen.getByRole('heading', { name: 'AREA créé' })).toBeDefined();
  });

  it('asks for the recipients before installing', async () => {
    show({ initialPlace: { template: 'release', isInstalling: true } });
    await press('button', 'Installer');
    expect(screen.getByText('Ajoute au moins une adresse.')).toBeDefined();
    const field = screen.getByRole('textbox', { name: 'Destinataires du mail' });
    await userEvent.type(field, 'qa@example.com');
    await press('button', 'Installer');
    expect(screen.getByRole('heading', { name: 'AREA créé' })).toBeDefined();
  });

  it('adds a source after its errors, then removes it', async () => {
    show({ initialPlace: { tab: 'sources' } });
    await press('button', 'Ajouter un store');
    const address = screen.getByRole('textbox', { name: 'Adresse du store' });
    await userEvent.type(address, 'https://modeles.example.org/store.json{Enter}');
    expect(screen.getByText(/Adresse injoignable/)).toBeDefined();
    await userEvent.clear(address);
    await userEvent.type(address, 'https://modeles.club.example/store.json{Enter}');
    await press('button', 'Ajouter ce store');
    expect(screen.getByText('Coche la case pour ajouter ce store.')).toBeDefined();
    await userEvent.click(screen.getByRole('checkbox'));
    await press('button', 'Ajouter ce store');
    expect(screen.getByText('Ciné-club')).toBeDefined();
    const [, , remove] = screen.getAllByRole('button', { name: 'Retirer' });
    if (remove) await userEvent.click(remove);
    await press('button', 'Retirer le store');
    expect(screen.queryByText('Ciné-club')).toBeNull();
  });
});
