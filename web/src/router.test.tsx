import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { describe, expect, it } from 'vitest';
import { routes } from './router';

function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  render(<RouterProvider router={router} />);
}

describe('routing', () => {
  it('shows the home page on /', () => {
    renderAt('/');

    expect(screen.getByRole('heading', { level: 1, name: 'Accueil' })).toBeInTheDocument();
    expect(document.title).toBe('Accueil · AREA');
  });

  it('shows the not-found page on an unknown address', () => {
    renderAt('/does-not-exist');

    expect(
      screen.getByRole('heading', { level: 1, name: 'Page introuvable' }),
    ).toBeInTheDocument();
    expect(document.title).toBe('Page introuvable · AREA');
  });

  it('moves focus to the new page heading after a navigation', async () => {
    const user = userEvent.setup();
    renderAt('/does-not-exist');

    await user.click(screen.getByRole('link', { name: "Retour à l'accueil" }));

    expect(screen.getByRole('heading', { level: 1, name: 'Accueil' })).toHaveFocus();
  });
});
