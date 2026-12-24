import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { RolloutSteps } from './RolloutSteps';

afterEach(cleanup);

describe('RolloutSteps', () => {
  it('says the state of each step and which one is current', () => {
    render(
      <RolloutSteps
        label="Release"
        hasRails
        stateLabels={{ done: 'Done', current: 'In progress', todo: 'To do' }}
        steps={[
          { id: '5', label: '5 %', note: 'Done on 12 Dec', state: 'done' },
          { id: '25', label: '25 %', note: 'Since yesterday', state: 'current', mark: '25 %' },
          { id: '100', label: '100 %', note: 'Next step', state: 'todo', mark: '100 %' },
        ]}
      />,
    );
    const steps = screen.getAllByRole('listitem');
    expect(steps.map((step) => step.getAttribute('aria-current'))).toEqual([null, 'step', null]);
    expect(steps[0]?.textContent).toContain('Done');
    expect(steps[2]?.textContent).toContain('To do');
  });

  it('can be titled and explained', () => {
    render(
      <RolloutSteps
        label="Release"
        title="Web users"
        stateLabels={{ done: 'Done', current: 'Now', todo: 'Next' }}
        steps={[]}
      >
        4 560 people today
      </RolloutSteps>,
    );
    expect(screen.getByText('Web users')).toBeDefined();
    expect(screen.getByText('4 560 people today')).toBeDefined();
  });
});
