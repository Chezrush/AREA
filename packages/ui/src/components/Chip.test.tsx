import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Chip } from './Chip';

afterEach(cleanup);

describe('Chip', () => {
  it('has no button unless it can be removed', () => {
    render(<Chip label="Discord" />);
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('is removed through a named button', async () => {
    const onRemove = vi.fn();
    render(<Chip label="Discord" onRemove={onRemove} removeLabel="Remove Discord" />);
    await userEvent.click(screen.getByRole('button', { name: 'Remove Discord' }));
    expect(onRemove).toHaveBeenCalledOnce();
  });

  it('leads somewhere with an address', () => {
    render(<Chip label="Issue triage" href="/areas/1" />);
    expect(screen.getByRole('link', { name: 'Issue triage' }).getAttribute('href')).toBe(
      '/areas/1',
    );
  });

  it('takes the colour of a syrup as a tag', () => {
    render(<Chip label="Beta" tone="curacao" />);
    expect(screen.getByText('Beta').parentElement?.className).toContain('--area-curacao');
  });

  it('can be large', () => {
    render(<Chip label="Dev" isLarge />);
    expect(screen.getByText('Dev').parentElement?.className).toContain('min-h-[46px]');
  });
});
