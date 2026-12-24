import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Panel } from './Panel';

afterEach(cleanup);

describe('Panel', () => {
  it('is a region named by its title', () => {
    render(
      <Panel title="Identity" level={3}>
        Content
      </Panel>,
    );
    expect(screen.getByRole('region', { name: 'Identity' })).toBeDefined();
    expect(screen.getByRole('heading', { level: 3, name: 'Identity' })).toBeDefined();
  });

  it('is one link named by its title when it has an address', () => {
    render(
      <Panel title="Twitch refuses some calls" href="#incident" tone="danger" eyebrow="Ongoing">
        Since 08:40
      </Panel>,
    );
    expect(screen.getByRole('link', { name: 'Twitch refuses some calls' })).toBeDefined();
    expect(screen.getByText('Ongoing')).toBeDefined();
  });

  it('has a roomier poster size for the application', () => {
    render(
      <Panel title="Password" size="poster">
        Changed 3 months ago.
      </Panel>,
    );
    expect(screen.getByRole('region', { name: 'Password' }).className).toContain('rounded-[38px]');
  });

  it('can do without a surface', () => {
    render(
      <Panel title="Nodes" isBare>
        Table
      </Panel>,
    );
    expect(screen.getByRole('region', { name: 'Nodes' }).className).not.toContain('bg-s1');
  });

  it('keeps its actions at the end of a row with a leading drawing', () => {
    render(
      <Panel
        title="Maintenance"
        leading={<span>drop</span>}
        actions={<button type="button">On</button>}
      >
        Off.
      </Panel>,
    );
    expect(screen.getByRole('region', { name: 'Maintenance' })).toBeDefined();
    expect(screen.getByRole('button', { name: 'On' })).toBeDefined();
  });

  it('writes a subtitle under the title, with or without a picture', () => {
    render(
      <>
        <Panel title="iOS" subtitle="TestFlight" leading={<span />}>
          one
        </Panel>
        <Panel title="Android" subtitle="Test APK">
          two
        </Panel>
      </>,
    );
    expect(screen.getByRole('region', { name: 'iOS' }).textContent).toBe('iOSTestFlightone');
    expect(screen.getByRole('region', { name: 'Android' }).textContent).toBe('AndroidTest APKtwo');
  });

  it('can be filled with the grenadine syrup', () => {
    render(
      <Panel title="Twitch" tone="grenadine">
        Access removed
      </Panel>,
    );
    const panel = screen.getByRole('region', { name: 'Twitch' });
    expect(panel.className).toContain('bg-(--tone)');
    expect(panel.className).not.toContain('bg-s1');
  });

  it('stays a link with something before its title', () => {
    render(
      <Panel title="Services" href="/services" leading={<span />}>
        Three connected
      </Panel>,
    );
    expect(screen.getByRole('link', { name: 'Services' }).getAttribute('href')).toBe('/services');
  });
});
