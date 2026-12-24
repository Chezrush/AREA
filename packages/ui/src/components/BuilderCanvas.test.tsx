import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BuilderCanvas } from './BuilderCanvas';

afterEach(cleanup);

describe('BuilderCanvas', () => {
  const common = {
    label: 'Steps',
    words: { when: 'When', condition: 'If', reactions: 'Then' },
    trigger: <p>Trigger</p>,
    endLabel: 'End',
    insertLabel: 'Insert',
    addLabel: 'Add a step',
  };
  const steps = [
    { id: 'a', node: <p>First</p> },
    { id: 'b', node: <p>Second</p> },
  ];

  it('inserts at the right place of a branch', async () => {
    const onInsert = vi.fn();
    render(<BuilderCanvas {...common} steps={steps} onInsert={onInsert} />);
    const [top, between] = screen.getAllByRole('button', { name: 'Insert' });
    await userEvent.click(top as HTMLElement);
    await userEvent.click(between as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Add a step' }));
    expect(onInsert.mock.calls).toEqual([
      ['then', 0],
      ['then', 1],
      ['then', 2],
    ]);
  });

  it('forks into two named branches under a condition', async () => {
    const onInsert = vi.fn();
    render(
      <BuilderCanvas
        {...common}
        condition={<p>Condition</p>}
        steps={steps}
        otherwise={{
          yesLabel: 'If yes',
          label: 'Otherwise',
          steps: [],
          placeholder: <p>Nothing</p>,
        }}
        onInsert={onInsert}
      />,
    );
    const branch = screen.getByRole('region', { name: 'Otherwise' });
    expect(within(branch).getByText('Nothing')).toBeDefined();
    await userEvent.click(within(branch).getByRole('button', { name: 'Add a step' }));
    expect(onInsert).toHaveBeenCalledExactlyOnceWith('otherwise', 0);
    expect(screen.getByText('If yes')).toBeDefined();
  });

  it('has no control when it is read only', () => {
    render(<BuilderCanvas {...common} steps={steps} />);
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('shows the placeholder while there is no reaction', () => {
    render(
      <BuilderCanvas {...common} hasTrigger={false} steps={[]} placeholder={<p>Add one</p>} />,
    );
    expect(screen.getByText('Add one')).toBeDefined();
    expect(screen.queryByText('If')).toBeNull();
  });

  it('shows the run of a first step, on both branches', () => {
    const run = { id: 'a', node: <p>First</p>, run: 'done' as const };
    const { container } = render(
      <BuilderCanvas
        {...common}
        condition={<p>Condition</p>}
        steps={[run]}
        otherwise={{ yesLabel: 'If yes', label: 'Otherwise', steps: [run], placeholder: null }}
      />,
    );
    expect(container.querySelectorAll('.fill-pistache')).toHaveLength(2);
  });

  it('inserts a first reaction after the condition, not between it and the trigger', async () => {
    const onInsert = vi.fn();
    render(
      <BuilderCanvas
        {...common}
        condition={<p>Condition</p>}
        steps={steps}
        otherwise={{ yesLabel: 'If yes', label: 'Otherwise', steps: [], placeholder: null }}
        onInsert={onInsert}
      />,
    );
    const [first] = screen.getAllByRole('button', { name: 'Insert' });
    const condition = screen.getByText('Condition');
    expect(condition.compareDocumentPosition(first as HTMLElement)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
    await userEvent.click(first as HTMLElement);
    expect(onInsert).toHaveBeenCalledExactlyOnceWith('then', 0);
  });
});
