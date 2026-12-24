import { palette } from '@area/ui-tokens';
import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { AreaBlockContext } from './ink';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

describe('StatusBadge', () => {
  it('writes the state in words', async () => {
    await render(<StatusBadge {...runStatus.failed} label="Failed" />);
    expect(screen.getByText('Failed')).toBeOnTheScreen();
  });

  it('is written in cassis inside a block of an AREA', async () => {
    await render(
      <AreaBlockContext.Provider value>
        <StatusBadge {...runStatus.succeeded} label="Done" />
      </AreaBlockContext.Provider>,
    );
    expect(screen.getByText('Done')).toHaveStyle({ color: palette.cassis });
  });

  it('stays pistache inside a block of an AREA while it runs', async () => {
    await render(
      <AreaBlockContext.Provider value>
        <StatusBadge {...runStatus.running} label="Running" />
      </AreaBlockContext.Provider>,
    );
    expect(screen.root).toHaveStyle({ backgroundColor: palette.pistache });
  });
});
