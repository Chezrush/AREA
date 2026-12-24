import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as team from './Team.stories';
import * as invitation from './TeamInvitation.stories';

vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const press = (name: string | RegExp) => userEvent.click(screen.getByRole('button', { name }));
const tab = (name: RegExp) => userEvent.click(screen.getByRole('tab', { name }));

describe('Team screen', () => {
  it('filters the AREAs, then removes a member and invites one', async () => {
    render(createElement(team.Default.render as FC));
    await userEvent.type(screen.getByRole('searchbox', { name: 'Rechercher' }), 'zzz');
    expect(screen.getByRole('heading', { name: 'Aucun AREA ne correspond' })).toBeDefined();
    await press('Tout afficher');
    await tab(/^Membres/);
    await press('Retirer Hugo Bernard de l’équipe');
    await userEvent.click(
      within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Retirer' }),
    );
    expect(screen.getByRole('tab', { name: /^Membres\s*7/ })).toBeDefined();
    await press('Inviter');
    const field = screen.getByRole('textbox', { name: 'Adresses e-mail' });
    await userEvent.type(field, 'julie@example{Enter}');
    expect(screen.getByText(/n’est pas une adresse complète/)).toBeDefined();
    await press('Retirer julie@example');
    await userEvent.type(field, 'julie@example.com{Enter}');
    await press('Envoyer 1 invitation');
    expect(screen.getByRole('heading', { name: 'Invitations en attente · 3' })).toBeDefined();
  });

  it('saves the settings, refuses a bad address and deletes only on the exact name', async () => {
    render(createElement(team.Settings.render as FC));
    const address = screen.getByRole('textbox', { name: 'Adresse' });
    await userEvent.type(address, ' x');
    await press('Enregistrer');
    expect(screen.getByText(/Seulement des lettres minuscules/)).toBeDefined();
    await press('Supprimer l’équipe');
    const dialog = screen.getByRole('alertdialog');
    const confirm = within(dialog).getByRole('button', { name: 'Supprimer l’équipe' });
    expect(confirm).toHaveProperty('disabled', true);
    await userEvent.type(within(dialog).getByRole('textbox'), 'Studio Léa');
    await userEvent.click(confirm);
    expect(screen.getByRole('heading', { name: 'Studio Léa est supprimée' })).toBeDefined();
  });

  it('shows a reader what they cannot do', () => {
    render(createElement(team.Reader.render as FC));
    expect(screen.getByRole('button', { name: 'Créer un AREA d’équipe' })).toHaveProperty(
      'disabled',
      true,
    );
    expect(screen.queryByRole('button', { name: 'Inviter' })).toBeNull();
  });

  it('creates a team from one’s own space and shows it empty', async () => {
    render(createElement(team.Create.render as FC));
    const name = screen.getByRole('textbox', { name: 'Nom de l’équipe' });
    await userEvent.clear(name);
    await press('Créer l’équipe');
    expect(screen.getByText('Donne un nom à l’équipe.')).toBeDefined();
    await userEvent.type(name, 'Club Photo');
    await press('Créer l’équipe');
    expect(screen.getByRole('heading', { level: 1 }).textContent).toContain('Club Photo');
    expect(screen.getByRole('heading', { name: 'Premier AREA d’équipe' })).toBeDefined();
  });

  it('joins a team from an invitation', async () => {
    render(createElement(invitation.Default.render as FC));
    await press('Rejoindre Studio Léa');
    expect(screen.getByRole('heading', { name: 'Te voilà dans l’équipe' })).toBeDefined();
  });
});
