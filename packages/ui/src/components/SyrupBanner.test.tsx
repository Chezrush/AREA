import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { SyrupBanner } from './SyrupBanner';

afterEach(cleanup);

describe('SyrupBanner', () => {
  it('writes its title at the asked level, with its actions', () => {
    render(
      <SyrupBanner
        tone="grenadine"
        level={3}
        title="Twitch"
        text="Paused"
        actions={<button type="button">Reconnect</button>}
      />,
    );
    expect(screen.getByRole('heading', { level: 3, name: 'Twitch' })).toBeDefined();
    expect(screen.getByRole('button', { name: 'Reconnect' })).toBeDefined();
  });

  it('keeps its actions under the text of a hero', () => {
    render(
      <SyrupBanner
        tone="pistache"
        size="hero"
        text="Text"
        actions={<button type="button">Go</button>}
      />,
    );
    expect(screen.getAllByRole('button')).toHaveLength(1);
    expect(screen.queryByRole('heading')).toBeNull();
  });

  it('turns the tokens over for the controls it holds, on a dark tone too', () => {
    const { container } = render(<SyrupBanner tone="cassis" text="Text" />);
    const classes = container.firstElementChild?.className;
    // The ground of an ink button is the block itself, not the light orgeat of a light syrup.
    expect(classes).toContain('[--tone-contrast:var(--area-cassis)]');
    expect(classes).toContain('[--area-ground:var(--tone-contrast)]');
    expect(classes).toContain('[--area-s2:color-mix');
  });
});
