import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ServiceState } from './ServiceState';

afterEach(cleanup);

describe('ServiceState', () => {
  it('writes the name of the service and its state', () => {
    render(<ServiceState drop={<i />} name="GitHub" status={<span>Done</span>} />);
    expect(screen.getByText('GitHub').textContent).toBe('GitHubDone');
  });
});
