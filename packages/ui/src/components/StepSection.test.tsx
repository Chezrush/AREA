import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { StepSection } from './StepSection';

afterEach(cleanup);

describe('StepSection', () => {
  it('names the part with its state in words and marks the current step', () => {
    render(
      <StepSection number={2} title="Settings" state="current" stateLabel="in progress">
        Fill
      </StepSection>,
    );
    const section = screen.getByRole('region', { name: 'Settings, in progress' });
    expect(section.getAttribute('aria-current')).toBe('step');
  });

  it('takes the punctuation of its name from the language', () => {
    render(
      <StepSection number={1} title="Comptes" state="done" stateLabel="fait" separator=" :">
        Ok
      </StepSection>,
    );
    expect(screen.getByRole('region', { name: /^Comptes ?: fait$/ })).toBeDefined();
  });
});
