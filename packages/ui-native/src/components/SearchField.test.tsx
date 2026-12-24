import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { SearchField } from './SearchField';

describe('SearchField', () => {
  it('empties itself with the named button', async () => {
    const onChange = jest.fn();
    await render(<SearchField label="Search" clearLabel="Clear" onChange={onChange} />);
    expect(screen.queryByRole('button', { name: 'Clear' })).toBeNull();
    await fireEvent.changeText(screen.getByLabelText('Search'), 'release');
    await fireEvent.press(screen.getByRole('button', { name: 'Clear' }));
    expect(onChange).toHaveBeenLastCalledWith('');
  });

  it('submits what is written', async () => {
    const onSubmit = jest.fn();
    await render(
      <SearchField label="Search" clearLabel="Clear" defaultValue="tri" onSubmit={onSubmit} />,
    );
    await fireEvent(screen.getByLabelText('Search'), 'submitEditing');
    expect(onSubmit).toHaveBeenCalledWith('tri');
  });
});
