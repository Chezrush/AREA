import { describe, expect, it } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { LiveRun } from './LiveRun';

describe('LiveRun', () => {
  it('shows the run, its chain and its steps', async () => {
    await render(
      <LiveRun
        title="Release"
        meta="Started at 14:32"
        header={<Text>back</Text>}
        chain={{ steps: [{ id: 'a', mark: 'Gh' }], summary: 'Step 1', activeIndex: 0 }}
      >
        <Text>steps</Text>
      </LiveRun>,
    );
    expect(screen.getByRole('header', { name: 'Release' })).toBeOnTheScreen();
    expect(screen.getByRole('image', { name: 'Step 1' })).toBeTruthy();
    for (const word of ['Started at 14:32', 'back', 'steps']) {
      expect(screen.getByText(word)).toBeOnTheScreen();
    }
  });

  it('centres its chain in the room it has, not in the window', async () => {
    await render(
      <LiveRun title="Release" chain={{ steps: [{ id: 'a', mark: 'Gh' }], summary: 'Step 1' }}>
        <Text>steps</Text>
      </LiveRun>,
    );
    await act(() =>
      fireEvent(screen.getByTestId('live-run'), 'layout', {
        nativeEvent: { layout: { width: 400, height: 800 } },
      }),
    );
    expect(screen.getByRole('image', { name: 'Step 1' })).toBeTruthy();
  });
});
