import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { FlowChain } from './FlowChain';

afterEach(cleanup);

describe('FlowChain', () => {
  const steps = [
    { id: 'a', mark: 'Gm' },
    { id: 'b', mark: 'Di' },
  ];

  it('is read as one sentence and marks the running step', () => {
    render(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={1} />);
    const chain = screen.getByRole('img', { name: 'Gmail, then Discord' });
    expect(chain.querySelector('[data-active]')?.textContent).toBe('Di');
  });
});
