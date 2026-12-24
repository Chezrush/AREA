import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BuilderStep, EmptyStep } from './BuilderStep';

afterEach(cleanup);

describe('BuilderStep', () => {
  it('says when it is selected and shows its error', async () => {
    const onPress = vi.fn();
    render(
      <BuilderStep
        mark={null}
        title="New email"
        isSelected
        error="Connect Gmail"
        onPress={onPress}
      />,
    );
    const button = screen.getByRole('button', { name: 'New email' });
    expect(button.getAttribute('aria-pressed')).toBe('true');
    const errorId = button.getAttribute('aria-describedby') ?? '';
    expect(document.getElementById(errorId)?.textContent).toBe('Connect Gmail');
    await userEvent.click(button);
    expect(onPress).toHaveBeenCalledOnce();
  });

  it('is only a note when it cannot be pressed', () => {
    render(<EmptyStep label="Do nothing" description="The AREA stops there" />);
    expect(screen.queryByRole('button')).toBeNull();
    expect(screen.getByText('The AREA stops there')).toBeDefined();
  });

  it('offers to add a step', async () => {
    const onPress = vi.fn();
    render(<EmptyStep label="Add a reaction" onPress={onPress} />);
    await userEvent.click(screen.getByRole('button', { name: 'Add a reaction' }));
    expect(onPress).toHaveBeenCalledOnce();
  });
});
