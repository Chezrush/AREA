import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AppBar } from './AppBar';

afterEach(cleanup);

describe('AppBar', () => {
  const back = { href: '/areas', label: 'Back' };

  it('edits the title through a labelled input', async () => {
    const onTitleChange = vi.fn();
    render(<AppBar back={back} overline="Name" title="Release" onTitleChange={onTitleChange} />);
    await userEvent.type(screen.getByRole('textbox', { name: 'Name' }), 's');
    expect(onTitleChange).toHaveBeenCalledExactlyOnceWith('Releases');
    expect(screen.getByRole('link', { name: 'Back' })).toBeDefined();
  });

  it('only shows the title when it cannot be changed', () => {
    render(<AppBar back={back} overline="Name" title="Release" />);
    expect(screen.queryByRole('textbox')).toBeNull();
    expect(screen.getByText('Release')).toBeDefined();
  });
});
