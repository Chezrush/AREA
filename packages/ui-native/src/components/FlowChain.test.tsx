import { describe, expect, it, jest } from '@jest/globals';
import { act, render, screen } from '@testing-library/react-native';
import { FlowChain } from './FlowChain';

const steps = [
  { id: 'a', mark: 'Gh' },
  { id: 'b', mark: 'Di' },
  { id: 'c', mark: 'Gm' },
];
const liquid = () => screen.getByTestId('liquid', { includeHiddenElements: true }).props.d;

describe('FlowChain', () => {
  it('is an image named by its summary', async () => {
    await render(<FlowChain steps={steps} summary="GitHub, then Discord, then Gmail" />);
    expect(screen.getByRole('image', { name: 'GitHub, then Discord, then Gmail' })).toBeTruthy();
    expect(liquid()).toBeTruthy();
  });

  it('is never taller than its drops', async () => {
    await render(<FlowChain steps={steps.slice(0, 2)} summary="Short" />);
    const { maxWidth, maxHeight, aspectRatio } = screen.getByRole('image').props.style;
    expect(maxHeight).toBeCloseTo(maxWidth / aspectRatio);
  });

  it('has no liquid when off', async () => {
    await render(<FlowChain steps={steps} summary="Paused" isOff />);
    expect(liquid()).toBeFalsy();
  });

  it('pours as far as the step reached', async () => {
    await render(<FlowChain steps={steps} summary="Full" />);
    const full = liquid();
    await render(<FlowChain steps={steps} summary="One" reached={0} />);
    expect(liquid().length).toBeLessThan(full.length);
  });

  it('lets a wave run through a full chain only', async () => {
    await render(<FlowChain steps={steps} summary="Passed" isRippling />);
    const still = liquid();
    await act(async () => {
      jest.advanceTimersByTime(200);
    });
    expect(liquid()).not.toEqual(still);
  });
});
