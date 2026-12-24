import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Pagination } from './Pagination';

afterEach(cleanup);

function Example() {
  const [page, setPage] = useState(1);
  return (
    <Pagination
      summary={`Page ${page}`}
      previousLabel="Previous"
      nextLabel="Next"
      {...(page > 1 && { onPrevious: () => setPage(page - 1) })}
      {...(page < 2 && { onNext: () => setPage(page + 1) })}
    />
  );
}

describe('Pagination', () => {
  it('disables the missing side and turns the page', async () => {
    const onNext = vi.fn();
    render(
      <Pagination summary="1–10 of 27" previousLabel="Previous" nextLabel="Next" onNext={onNext} />,
    );
    expect(screen.getByRole('button', { name: 'Previous' })).toHaveProperty('disabled', true);
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(onNext).toHaveBeenCalledOnce();
  });

  it('moves the focus to the other side when the pressed one gets disabled', async () => {
    render(<Example />);
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Previous' }));
  });
});
