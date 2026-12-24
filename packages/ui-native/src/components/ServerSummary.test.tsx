import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { ServerSummary } from './ServerSummary';

describe('ServerSummary', () => {
  it('names the services that the drops only mark', async () => {
    await render(
      <ServerSummary
        title="7 services"
        services={[
          { mark: 'Gh', name: 'GitHub', color: 'cassis' },
          { mark: 'Di', name: 'Discord', color: 'curacao' },
        ]}
      />,
    );
    expect(screen.getByText('GitHub, Discord')).toBeOnTheScreen();
  });
});
