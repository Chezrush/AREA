import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { CheckList } from './CheckList';

describe('CheckList', () => {
  it('says in words what a tick or a cross means', async () => {
    await render(
      <CheckList
        allowedLabel="Allowed"
        deniedLabel="Not allowed"
        items={[{ label: 'Read' }, { label: 'Manage', isAllowed: false }]}
      />,
    );
    expect(screen.getByLabelText('Allowed: Read')).toBeOnTheScreen();
    expect(screen.getByLabelText('Not allowed: Manage')).toBeOnTheScreen();
  });
});
