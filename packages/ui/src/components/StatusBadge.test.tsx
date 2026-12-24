import { cleanup, render, screen } from '@testing-library/react';
import { CircleCheck } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

afterEach(cleanup);

describe('StatusBadge', () => {
  it('writes the state as a word', () => {
    render(<StatusBadge kind="ok" icon={CircleCheck} label="Succeeded" />);
    expect(screen.getByText('Succeeded').textContent).toBe('Succeeded');
  });

  it('gives every run state its own icon', () => {
    const icons = Object.values(runStatus).map((status) => status.icon);
    expect(new Set(icons).size).toBe(9);
  });
});
