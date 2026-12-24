import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { TeamHeader } from './TeamHeader';

describe('TeamHeader', () => {
  it('writes how many members there are', async () => {
    await render(
      <TeamHeader
        initials="SL"
        color="curacao"
        countLabel="8 members"
        members={[{ initials: 'LM', color: 'litchi' }]}
      />,
    );
    expect(screen.getByText('8 members')).toBeOnTheScreen();
  });
});
