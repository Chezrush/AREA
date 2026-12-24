import { describe, expect, it, jest } from '@jest/globals';
import { act, render, screen } from '@testing-library/react-native';
import { AccessibilityInfo } from 'react-native';
import { ThemeProvider } from '../theme';
import { Splash } from './Splash';
import { cameraAt, sparkAt, sparks, strokeAt, strokes } from './splash-frame';

describe('Splash', () => {
  it('is named and tells when it is over', async () => {
    jest.useFakeTimers();
    const onDone = jest.fn();
    await render(<Splash label="AREA" onDone={onDone} />);
    expect(screen.getByRole('image', { name: 'AREA' })).toBeTruthy();
    await act(() => jest.advanceTimersByTime(2800));
    expect(onDone).toHaveBeenCalledTimes(1);
    jest.useRealTimers();
  });

  it('writes the word at once when motion is reduced', async () => {
    jest.spyOn(AccessibilityInfo, 'isReduceMotionEnabled').mockResolvedValue(true);
    await render(
      <ThemeProvider>
        <Splash label="AREA" />
      </ThemeProvider>,
    );
    const drawn = screen.getAllByTestId('stroke', { includeHiddenElements: true });
    expect(drawn).toHaveLength(strokes.length);
    jest.restoreAllMocks();
  });
});

describe('splash frames', () => {
  it('start with an upright drop and end with every stroke drawn', () => {
    const [first] = strokes;
    if (!first) throw new Error('no stroke');
    expect(strokeAt(first, 0).transform).toContain('rotate(-28.5 4 42)');
    expect(strokeAt(first, 3)).toEqual({ transform: 'rotate(0 4 42)', offset: 0, isShown: true });
    expect(cameraAt(3)).toBe('translate(40.7 374.9) scale(2.05)');
  });

  it('show a spark only while it flies', () => {
    const [spark] = sparks;
    if (!spark) throw new Error('no spark');
    expect(sparkAt(spark, 0)).toBeUndefined();
    expect(sparkAt(spark, spark.at + 0.1)).toBeDefined();
    expect(sparkAt(spark, 3)).toBeUndefined();
  });
});
