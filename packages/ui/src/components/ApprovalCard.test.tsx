import { cleanup, render, screen } from '@testing-library/react';
import { Trash2 } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { ApprovalCard } from './ApprovalCard';

afterEach(cleanup);

describe('ApprovalCard', () => {
  it('is an article named by the action, with its state and consequences', () => {
    render(
      <ApprovalCard
        title="Delete the account"
        status="Pending"
        facts={[{ icon: Trash2, text: '3 AREAs are deleted.' }]}
        meta="Asked by Sofia"
      />,
    );
    const card = screen.getByRole('article', { name: 'Delete the account' });
    expect(card.textContent).toContain('Pending');
    expect(screen.getByRole('listitem').textContent).toBe('3 AREAs are deleted.');
  });
});
