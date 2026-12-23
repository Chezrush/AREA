import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { StepConnector } from './StepConnector';

afterEach(cleanup);

describe('StepConnector', () => {
  it('names its branch and its insert button', async () => {
    const onInsert = vi.fn();
    render(<StepConnector branch="otherwise" onInsert={onInsert} insertLabel="Add a step" />);
    await userEvent.click(screen.getByRole('button', { name: 'Add a step' }));
    expect(onInsert).toHaveBeenCalledOnce();
    expect(screen.getByText('otherwise')).toBeDefined();
  });
});
