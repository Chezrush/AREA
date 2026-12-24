import { describe, expect, it } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { RunTimeline, type TimelineStep } from './RunTimeline';

const step: TimelineStep = {
  id: 'a',
  title: 'Read the stream',
  state: 'failed',
  stateLabel: 'Failed',
  attempts: '3 attempts',
  panels: [{ title: 'Received', rows: [{ label: 'Channel', value: 'lea_live' }] }],
};

describe('RunTimeline', () => {
  it('shows the state in words and the values', async () => {
    await render(<RunTimeline label="Run" steps={[step]} />);
    for (const word of ['Failed', '3 attempts', 'Received', 'lea_live']) {
      expect(screen.getByText(word)).toBeOnTheScreen();
    }
  });

  it('folds the values under a named button', async () => {
    await render(<RunTimeline label="Run" steps={[{ ...step, panelsLabel: 'Details' }]} />);
    const button = screen.getByRole('button', { name: 'Details' });
    expect(screen.queryByText('lea_live')).toBeNull();
    expect(button).toBeCollapsed();
    await fireEvent.press(button);
    expect(screen.getByText('lea_live')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Details' })).toBeExpanded();
  });

  it('opens folded values at the start and folds a second group', async () => {
    await render(
      <RunTimeline
        label="Run"
        steps={[
          {
            ...step,
            panelsLabel: 'Details',
            isPanelsOpen: true,
            isAhead: true,
            more: {
              label: 'Technical detail',
              panels: [{ title: 'Answer', rows: [{ label: 'Code', value: '401' }] }],
            },
          },
        ]}
      />,
    );
    expect(screen.getByText('lea_live')).toBeOnTheScreen();
    expect(screen.queryByText('401')).toBeNull();
    await fireEvent.press(screen.getByRole('button', { name: 'Technical detail' }));
    expect(screen.getByText('401')).toBeOnTheScreen();
  });
});
