import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { StepChain } from './StepChain';

afterEach(cleanup);

describe('StepChain', () => {
  it('lists the steps and their notes, without the links between them', () => {
    const step = (id: string) => ({
      id,
      mark: null,
      title: `Title ${id}`,
      subtitle: 'Service',
      position: `Step ${id}`,
    });
    render(<StepChain label="Chain" steps={[{ ...step('1'), note: 'Otherwise' }, step('2')]} />);
    expect(screen.getByRole('list', { name: 'Chain' })).toBeDefined();
    expect(screen.getAllByRole('listitem').map((item) => item.textContent)).toEqual([
      'Title 1ServiceStep 1Otherwise',
      'Title 2ServiceStep 2',
    ]);
  });

  it('ends a step with its status instead of a position', () => {
    render(
      <StepChain
        label="Chain"
        steps={[
          {
            id: 'a',
            mark: null,
            title: 'Live',
            subtitle: 'Twitch',
            status: 'Ready',
            isTrigger: true,
          },
        ]}
      />,
    );
    expect(screen.getByRole('listitem').textContent).toBe('LiveTwitchReady');
  });
});
