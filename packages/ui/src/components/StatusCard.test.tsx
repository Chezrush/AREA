import { cleanup, render, screen } from '@testing-library/react';
import { Server } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { StatusCard } from './StatusCard';

afterEach(cleanup);

describe('StatusCard', () => {
  it('is one link with the title, the state and the detail', () => {
    render(<StatusCard icon={Server} title="API" badge="OK" detail="182 ms" href="/infra" />);
    expect(screen.getByRole('link').textContent).toBe('APIOK182 ms');
  });
});
