// @vitest-environment jsdom
import { composeStories } from '@storybook/react-vite';
import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as builder from './Builder.stories';
import * as importInvalid from './ImportInvalid.stories';
import { readAreaFile, writeAreaFile } from './import-file';

vi.setConfig({ testTimeout: 30_000 });
afterEach(() => {
  cleanup();
  window.sessionStorage.clear();
});

const { Empty, ToFix, UnsavedChanges } = composeStories(builder);
const { Refused } = composeStories(importInvalid);

describe('Builder', () => {
  it('builds an AREA from nothing and saves it', async () => {
    const user = userEvent.setup();
    render(<Empty />);
    const save = () => screen.getByRole('button', { name: 'Enregistrer' });
    expect(save().hasAttribute('disabled')).toBe(true);

    await user.click(screen.getByRole('button', { name: /Choisir un déclencheur/ }));
    await user.click(screen.getByRole('button', { name: /^GitHub/ }));
    await user.click(screen.getByRole('button', { name: /Une release est publiée/ }));
    await user.click(screen.getByRole('button', { name: /Ajouter une réaction/ }));
    await user.click(screen.getByRole('button', { name: /^Gmail/ }));
    await user.click(screen.getByRole('button', { name: /Envoyer un mail/ }));

    await user.click(save());
    expect(screen.getByText('Il manque un destinataire.')).toBeDefined();
    await user.type(screen.getByRole('textbox', { name: 'À' }), 'team@example.com');
    for (const at of [0, 1]) {
      const inserts = screen.getAllByRole('button', { name: 'Insérer une valeur' });
      await user.click(inserts[at] as HTMLElement);
      await user.click(screen.getByRole('button', { name: /Version/ }));
    }
    await user.click(save());
    expect(screen.getByText('Enregistré à l’instant')).toBeDefined();
  });

  it('adds a condition with its two branches', async () => {
    const user = userEvent.setup();
    render(<Empty />);
    await user.click(screen.getByRole('button', { name: /Choisir un déclencheur/ }));
    await user.click(screen.getByRole('button', { name: /^GitHub/ }));
    await user.click(screen.getByRole('button', { name: /Une release est publiée/ }));
    await user.click(screen.getByRole('button', { name: /Ajouter une condition/ }));
    expect(screen.getByRole('region', { name: 'Sinon' })).toBeDefined();
    await user.click(screen.getByRole('button', { name: 'Retirer la condition' }));
    expect(screen.queryByRole('region', { name: 'Sinon' })).toBeNull();
  });

  it('reorders and deletes the reactions, and closes with Escape', async () => {
    const user = userEvent.setup();
    const { container } = render(<ToFix />);
    const order = () =>
      [...container.querySelectorAll('[data-step]')].map((node) => node.getAttribute('data-step'));
    await user.click(screen.getByRole('button', { name: 'Monter' }));
    expect(order().slice(0, 4)).toEqual(['t', 'condition', 'gmail', 'discord']);
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    expect(order()).not.toContain('gmail');
    await user.click(screen.getByRole('button', { name: /Créer un événement/ }));
    expect(screen.getByRole('complementary', { name: 'Créer un événement' })).toBeDefined();
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('complementary')).toBeNull();
  });

  it('warns before leaving with unsaved changes', async () => {
    const user = userEvent.setup();
    render(<UnsavedChanges />);
    const dialog = screen.getByRole('dialog', { name: 'Quitter sans enregistrer ?' });
    await user.click(within(dialog).getByRole('button', { name: 'Annuler' }));
    await user.click(screen.getByRole('link', { name: 'Revenir à Mes AREA' }));
    await user.click(screen.getByRole('button', { name: 'Quitter sans enregistrer' }));
    expect(screen.getByRole('button', { name: 'Rouvrir le builder' })).toBeDefined();
  });

  it('runs a test with an example value', async () => {
    const user = userEvent.setup();
    const { Long } = composeStories(builder);
    render(<Long />);
    await user.click(screen.getByRole('button', { name: 'Tester' }));
    await user.click(screen.getByRole('button', { name: 'Lancer le test' }));
    expect(screen.getByText('En cours, étape 1 sur 7')).toBeDefined();
    await user.click(screen.getByRole('button', { name: 'Fermer le test' }));
    expect(screen.getByText('Enregistré à 14:20')).toBeDefined();
  });
});

describe('Import of a file', () => {
  it('accepts its own export and refuses a changed one', () => {
    const file = writeAreaFile({ name: 'A', steps: [{ service: 'github' }], condition: false });
    expect(readAreaFile(file)).toHaveProperty('area');
    expect(readAreaFile(file.replace('"A"', '"B"'))).toEqual({
      refusals: [{ reason: 'checksum' }],
    });
    expect(readAreaFile('nope')).toEqual({ refusals: [{ reason: 'syntax' }] });
  });

  it('says why the file of the board is refused', async () => {
    const user = userEvent.setup();
    render(<Refused />);
    expect(screen.getByRole('region', { name: 'Importer un fichier' }).textContent).toContain(
      'Fichier refusé',
    );
    await user.click(screen.getByRole('button', { name: 'Détail technique' }));
    expect(screen.getByText(/valeur inconnue « shell »/)).toBeDefined();
  });
});
