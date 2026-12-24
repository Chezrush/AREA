import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { StepConnector } from './StepConnector';

describe('StepConnector', () => {
  it('writes its branch and its end', async () => {
    await render(<StepConnector branch="otherwise" endLabel="End" />);
    expect(screen.getByText('otherwise')).toBeOnTheScreen();
    expect(screen.getByText('End')).toBeOnTheScreen();
  });

  it('shows the relay only while live', async () => {
    await render(<StepConnector />);
    expect(screen.queryByTestId('relay')).toBeNull();
    await render(<StepConnector isLive />);
    expect(screen.getByTestId('relay')).toBeOnTheScreen();
  });
});
