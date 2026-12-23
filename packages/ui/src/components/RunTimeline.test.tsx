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
});
