import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { OgCard } from './OgCard';

afterEach(cleanup);

describe('OgCard', () => {
  it('is one image named by its kind and title, scaled to the asked width', () => {
    render(<OgCard tone="mandarine" kindLabel="Shared AREA" title="Live" width={600} />);
    const card = screen.getByRole('img', { name: 'Shared AREA: Live' });
    expect(card.style.height).toBe('315px');
  });

  it('draws what it is given', () => {
    const { container } = render(
      <OgCard
        tone="litchi"
        kindLabel="Configuration"
        title="Kit"
        owner={{ initials: 'LM', name: 'Léa', detail: '@lea' }}
        list={[
          { id: 'a', name: 'Live Twitch', chain: [{ id: 'tw', mark: 'Tw', color: 'litchi' }] },
        ]}
      />,
    );
    expect(container.textContent).toContain('Live Twitch');
    expect(container.textContent).toContain('@lea');
  });

  it('takes the punctuation of its name from the language', () => {
    render(<OgCard tone="mandarine" kindLabel="AREA" title="Live" separator=" :" />);
    expect(screen.getByRole('img', { name: 'AREA : Live' })).toBeDefined();
  });
});
