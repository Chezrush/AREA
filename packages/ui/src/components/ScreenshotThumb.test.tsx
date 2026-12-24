import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ScreenshotThumb } from './ScreenshotThumb';

afterEach(cleanup);

describe('ScreenshotThumb', () => {
  it('has a text alternative with and without a picture', () => {
    render(
      <>
        <ScreenshotThumb label="Sketch" />
        <ScreenshotThumb label="Capture" src="/capture.png" />
      </>,
    );
    expect(screen.getByRole('img', { name: 'Sketch' })).toBeDefined();
    expect(screen.getByRole('img', { name: 'Capture' }).getAttribute('src')).toBe('/capture.png');
  });
});
