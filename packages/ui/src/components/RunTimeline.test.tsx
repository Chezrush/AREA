import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { RunTimeline } from './RunTimeline';

afterEach(cleanup);

describe('RunTimeline', () => {
  it('lists the steps in order with their state', () => {
    render(
      <RunTimeline
        label="Run"
        steps={[
          { id: '1', title: 'New email', state: 'succeeded', stateLabel: 'Succeeded' },
          { id: '2', title: 'Post', state: 'failed', stateLabel: 'Failed' },
        ]}
      />,
    );
    const items = screen.getAllByRole('listitem').map((item) => item.textContent);
    expect(items).toEqual(['New emailSucceeded', 'PostFailed']);
  });

  it('shows what a step received and how it went', () => {
    render(
      <RunTimeline
        label="Run"
        steps={[
          {
            id: '1',
            title: 'Post',
            state: 'failed',
            stateLabel: 'Failed',
            attempts: '3 attempts',
            panels: [{ title: 'Received', rows: [{ label: 'Channel', value: '#news' }] }],
            note: 'The other branch was not used',
          },
        ]}
      />,
    );
    expect(screen.getByRole('term').textContent).toBe('Channel');
    expect(screen.getByRole('definition').textContent).toBe('#news');
    expect(screen.getByText('3 attempts')).toBeDefined();
    expect(screen.getByText('The other branch was not used')).toBeDefined();
  });
});
