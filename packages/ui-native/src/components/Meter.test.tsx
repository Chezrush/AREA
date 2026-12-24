import { palette } from '@area/ui-tokens';
import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Meter } from './Meter';

describe('Meter', () => {
  it('announces its value in words', async () => {
    await render(<Meter label="Connected" value={3} max={5} valueLabel="3 of 5" />);
    const meter = screen.getByRole('progressbar', { name: 'Connected' });
    expect(meter).toHaveAccessibilityValue({ min: 0, max: 5, now: 3, text: '3 of 5' });
  });

  it('writes a percentage kept within the range', async () => {
    await render(<Meter label="Runs" value={140} />);
    expect(screen.getByText('100%')).toBeOnTheScreen();
  });

  it('can leave its value to the label and warn in grenadine', async () => {
    await render(<Meter label="Expires in 2 h" value={30} tone="danger" isValueHidden />);
    expect(screen.queryByText('30%')).toBeNull();
    expect(screen.getByRole('progressbar').props.accessibilityValue.text).toBe('30%');
    expect(screen.getByTestId('fill', { includeHiddenElements: true })).toHaveStyle({
      backgroundColor: palette.grenadine,
    });
  });
});
