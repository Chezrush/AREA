import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { StepList } from './StepList';

describe('StepList', () => {
  it('numbers the steps of a named list', async () => {
    await render(
      <StepList
        label="Steps"
        steps={[
          { id: 'a', title: 'First', note: 'Otherwise nothing' },
          { id: 'b', title: 'Second', subtitle: 'Gmail', isAhead: true },
        ]}
      />,
    );
    expect(screen.getByLabelText('Steps')).toBeTruthy();
    for (const word of ['1', '2', 'First', 'Gmail', 'Otherwise nothing']) {
      expect(screen.getByText(word)).toBeOnTheScreen();
    }
  });

  it('presses a step that opens something', async () => {
    const onPress = jest.fn();
    await render(<StepList label="Steps" steps={[{ id: 'a', title: 'First', onPress }]} />);
    await fireEvent.press(screen.getByRole('button'));
    expect(onPress).toHaveBeenCalled();
  });
});
