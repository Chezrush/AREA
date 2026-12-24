import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { InspectorPanel } from './InspectorPanel';

afterEach(cleanup);

describe('InspectorPanel', () => {
  it('is named by its title and closes', async () => {
    const onClose = vi.fn();
    render(
      <InspectorPanel title="Condition" onClose={onClose} closeLabel="Close">
        Fields
      </InspectorPanel>,
    );
    expect(screen.getByRole('complementary', { name: 'Condition' })).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('goes back to its previous screen', async () => {
    const onBack = vi.fn();
    render(
      <InspectorPanel title="Discord" onBack={onBack} backLabel="Back">
        Reactions
      </InspectorPanel>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(onBack).toHaveBeenCalledOnce();
  });
});
