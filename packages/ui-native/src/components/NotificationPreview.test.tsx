import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { NotificationPreview } from './NotificationPreview';

describe('NotificationPreview', () => {
  it('is read as one block', async () => {
    await render(
      <NotificationPreview icon={null} app="AREA" time="now" title="Failed" body="Reconnect." />,
    );
    expect(screen.getByLabelText('AREA, now, Failed, Reconnect.')).toBeOnTheScreen();
  });
});
