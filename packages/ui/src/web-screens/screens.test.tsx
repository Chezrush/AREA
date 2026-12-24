import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AreaList } from './AreaList.stories';
import { History } from './History.stories';
import { Profile } from './Profile.stories';
import { Run } from './Run.stories';
import { Services } from './Services.stories';
import { Settings } from './Settings.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(() => {
  cleanup();
  window.sessionStorage.clear();
});

describe('Web screens', () => {
  it('filters the list of AREAs and comes back from an empty search', async () => {
    render(<AreaList />);
    await userEvent.type(screen.getByRole('searchbox'), 'spotify');
    expect(screen.getByRole('heading', { name: 'Mon artiste du moment' })).toBeDefined();
    expect(screen.queryByRole('heading', { name: 'Tri des issues' })).toBeNull();
    await userEvent.type(screen.getByRole('searchbox'), 'zzz');
    await userEvent.click(
      screen.getByRole('button', { name: 'Effacer la recherche et le filtre' }),
    );
    expect(screen.getByRole('heading', { name: 'Tri des issues' })).toBeDefined();
  });

  it('keeps the runs of one state in the history', async () => {
    render(<History />);
    expect(screen.getAllByRole('link', { name: 'Tri des issues' })).toHaveLength(2);
    await userEvent.click(screen.getByRole('radio', { name: /Échouées/ }));
    expect(screen.queryByRole('link', { name: 'Tri des issues' })).toBeNull();
    expect(screen.getByRole('link', { name: 'Live Twitch' })).toBeDefined();
  });

  it('runs a failed run again', async () => {
    render(<Run outcome="failed" />);
    await userEvent.click(screen.getAllByRole('button', { name: 'Relancer' })[0] as HTMLElement);
    expect(screen.getByRole('status').textContent).toBe('En cours, étape 4 sur 6');
  });

  it('asks before it disconnects a service', async () => {
    render(<Services />);
    const github = screen.getByRole('article', { name: 'GitHub' });
    await userEvent.click(within(github).getByRole('button', { name: 'Déconnecter' }));
    await userEvent.click(screen.getByRole('button', { name: 'Déconnecter et mettre en pause' }));
    expect(screen.getByRole('button', { name: 'Ajouter GitHub' })).toBeDefined();
  });

  it('changes the language of the interface', async () => {
    render(<Settings />);
    await userEvent.click(screen.getByRole('button', { name: /Langue de l’interface/ }));
    await userEvent.click(screen.getByRole('option', { name: 'English' }));
    expect(screen.getByRole('heading', { level: 1, name: 'Settings' })).toBeDefined();
  });

  it('checks the profile, and the email typed before the account is deleted', async () => {
    const onNavigate = vi.fn();
    render(<Profile onNavigate={onNavigate} />);
    await userEvent.clear(screen.getByRole('textbox', { name: 'Nom' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Écris ton nom.')).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer mon compte' }));
    const dialog = screen.getByRole('alertdialog');
    const remove = within(dialog).getByRole('button', { name: 'Supprimer définitivement' });
    await userEvent.click(remove);
    expect(onNavigate).not.toHaveBeenCalled();
    await userEvent.type(within(dialog).getByRole('textbox'), 'lea@example.com');
    await userEvent.click(remove);
    expect(onNavigate).toHaveBeenCalledWith('#/sign-up');
  });
});
