import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { NotificationPreview } from './NotificationPreview';

afterEach(cleanup);

describe('NotificationPreview', () => {
  it('is a figure named by its caption, for each system', () => {
    for (const platform of ['ios', 'android'] as const) {
      render(
        <NotificationPreview
          platform={platform}
          caption={`On ${platform}`}
          appName="AREA"
          time="now"
          title="Reconnect Twitch"
          body="Access was withdrawn."
        />,
      );
      expect(screen.getByRole('figure', { name: `On ${platform}` }).textContent).toContain(
        'Reconnect Twitch',
      );
    }
    expect(screen.queryByRole('img')).toBeNull();
  });
});
