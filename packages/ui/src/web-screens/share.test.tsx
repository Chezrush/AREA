import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import share from './Share.stories';
import shareImage from './ShareImage.stories';

vi.setConfig({ testTimeout: 30_000 });
afterEach(() => {
  cleanup();
  window.sessionStorage.clear();
});

const open = (meta: { component?: unknown }) => render(createElement(meta.component as FC));

const upload = async (content: string) => {
  const input = document.querySelector('input[type="file"]') as HTMLInputElement;
  const file = new File([content], 'kit.area.json', { type: 'application/json' });
  // jsdom has no File.text().
  Object.defineProperty(file, 'text', { value: async () => content });
  await userEvent.upload(input, file);
};

describe('sharing screens', () => {
  it('checks a file and asks for the accounts before creating anything', async () => {
    open(share);
    await upload(JSON.stringify({ name: 'Kit', steps: 2, services: ['tw'] }));
    await userEvent.click(await screen.findByRole('button', { name: 'Créer l’AREA' }));
    expect(screen.getByText('Choisis un compte pour continuer.')).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: /Ton compte Twitch/ }));
    await userEvent.click(screen.getByRole('option', { name: 'lea@example.com' }));
    await userEvent.click(screen.getByRole('button', { name: 'Créer l’AREA' }));
    expect(screen.getByText(/« Kit » est créé, en pause/)).toBeDefined();
  });

  it('refuses a file that is no AREA', async () => {
    open(share);
    await upload('not json');
    await waitFor(() => expect(screen.getByRole('alert')).toBeDefined());
  });

  it('drops the title and the name from the image of a private page', async () => {
    open(shareImage);
    expect(screen.getAllByRole('img', { name: 'AREA partagé : Live Twitch' })).toHaveLength(2);
    await userEvent.click(screen.getByRole('switch', { name: 'Page publique' }));
    expect(screen.getAllByRole('img', { name: 'area.example : Un AREA privé' })).toHaveLength(2);
  });
});
