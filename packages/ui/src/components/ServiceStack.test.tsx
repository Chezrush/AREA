import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ServiceStack } from './ServiceStack';

afterEach(cleanup);

describe('ServiceStack', () => {
  it('is one image named by the services it shows', () => {
    render(
      <ServiceStack
        label="Gmail and Discord"
        services={[
          { id: 'gm', mark: 'Gm' },
          { id: 'di', mark: 'Di' },
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Gmail and Discord' }).textContent).toBe('GmDi');
  });
});
