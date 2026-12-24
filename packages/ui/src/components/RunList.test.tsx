import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { RunList, RunRow } from './RunList';

afterEach(cleanup);

describe('RunList', () => {
  it('lists runs in a named region and links each by its title', () => {
    render(
      <RunList title="Today">
        <RunRow title="Release" subtitle="v2" time="14:32" href="/runs/1" />
        <RunRow title="Triage" subtitle="#212" />
      </RunList>,
    );
    expect(screen.getByRole('region', { name: 'Today' })).toBeDefined();
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByRole('link', { name: 'Release' }).getAttribute('href')).toBe('/runs/1');
  });

  it('can be named without a visible title', () => {
    render(<RunList label="Team AREAs">{null}</RunList>);
    expect(screen.getByRole('region', { name: 'Team AREAs' })).toBeDefined();
  });

  it('keeps the status of a row without a chain', () => {
    render(
      <RunList title="Today" isDivided>
        <RunRow title="Release" subtitle="v2" status={<span>Done</span>} />
      </RunList>,
    );
    expect(screen.getByRole('listitem').textContent).toContain('Done');
  });
});
