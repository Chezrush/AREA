import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { NumberStepper } from './NumberStepper';
import { SettingList, SettingRow } from './SettingRow';

afterEach(cleanup);

describe('SettingRow', () => {
  it('names and describes its control', () => {
    render(
      <SettingList label="Settings">
        <SettingRow title="Attempts" description="Before a run fails for good." note="Default: 5">
          {({ labelledBy, describedBy }) => (
            <NumberStepper
              aria-labelledby={labelledBy}
              aria-describedby={describedBy}
              value={4}
              onChange={() => {}}
              minValue={1}
              maxValue={10}
              unit="attempts"
              decrementLabel="Fewer"
              incrementLabel="More"
            />
          )}
        </SettingRow>
      </SettingList>,
    );
    const input = screen.getByRole('textbox', { name: 'Attempts' });
    const ids = input.getAttribute('aria-describedby')?.split(' ') ?? [];
    expect(ids.map((id) => document.getElementById(id)?.textContent).join('')).toContain(
      'Default: 5',
    );
  });
});
