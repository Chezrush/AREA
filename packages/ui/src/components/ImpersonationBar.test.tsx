import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ImpersonationBar } from './ImpersonationBar';

afterEach(cleanup);

describe('ImpersonationBar', () => {
  it('says whose account is open and ends the access', async () => {
    const onEnd = vi.fn();
    render(
      <ImpersonationBar
        title="Account of Léa"
        detail="Read only"
        timeLeft="24:12"
        timeLabel="Time left"
        endLabel="End"
        onEnd={onEnd}
      >
        Page
      </ImpersonationBar>,
    );
    expect(screen.getByRole('region', { name: 'Account of Léa' }).textContent).toContain(
      'Time left24:12',
    );
    await userEvent.click(screen.getByRole('button', { name: 'End' }));
    expect(onEnd).toHaveBeenCalledOnce();
  });
});
