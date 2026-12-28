import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { AreaCard, AreaStack } from './AreaCard';

afterEach(cleanup);

describe('AreaCard', () => {
  it('links from its name, not from the whole card', () => {
    render(
      <AreaCard
        name="Digest"
        href="/areas/1"
        chain={null}
        actions={<button type="button">Pause</button>}
      />,
    );
    const link = screen.getByRole('link', { name: 'Digest' });
    expect(within(link).queryByRole('button')).toBeNull();
    expect(screen.getByRole('heading', { name: 'Digest' })).toBeDefined();
  });

  it('dries up when paused, unless it needs an action', () => {
    const { rerender } = render(<AreaCard name="Digest" href="/a" chain={null} isPaused />);
    expect(screen.getByRole('article').getAttribute('data-paused')).toBe('true');
    rerender(<AreaCard name="Digest" href="/a" chain={null} isPaused needsAction />);
    expect(screen.getByRole('article').getAttribute('data-paused')).toBeNull();
  });

  it('writes what it does and what it needs', () => {
    render(
      <AreaCard
        name="Live"
        href="/a"
        chain={null}
        description="Tell me when a channel goes live"
        services="Twitch, then Discord"
        notice="Twitch asks for a new authorisation."
        callToAction={<button type="button">Reconnect</button>}
      />,
    );
    expect(screen.getByText('Tell me when a channel goes live')).toBeDefined();
    expect(screen.getByText('Twitch, then Discord')).toBeDefined();
    expect(screen.getByText('Twitch asks for a new authorisation.')).toBeDefined();
    expect(screen.getByRole('button', { name: 'Reconnect' })).toBeDefined();
  });
});

describe('AreaStack', () => {
  it('lists its blocks, the first on top', () => {
    render(
      <AreaStack label="All AREAs">
        <AreaCard key="a" name="One" href="/1" chain={null} />
        <AreaCard key="b" name="Two" href="/2" chain={null} />
      </AreaStack>,
    );
    const items = within(screen.getByRole('list', { name: 'All AREAs' })).getAllByRole('listitem');
    expect(items.map((item) => item.style.zIndex)).toEqual(['2', '1']);
  });

  it('takes the level of its title and the id of its link', () => {
    render(<AreaCard name="Digest" level={2} linkId="area-1" href="/areas/1" chain={null} />);
    expect(screen.getByRole('heading', { level: 2, name: 'Digest' })).toBeDefined();
    expect(screen.getByRole('link', { name: 'Digest' }).id).toBe('area-1');
  });
});
