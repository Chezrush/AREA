import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FileButton, FileDrop, FileSummary } from './FileDrop';

afterEach(cleanup);

describe('FileDrop', () => {
  it('gives the chosen file', async () => {
    const onSelect = vi.fn();
    const { container } = render(
      <FileDrop label="Drop a file" hint="or click" onSelect={onSelect} />,
    );
    const file = new File(['{}'], 'release.area.json');
    const input = container.querySelector('input[type="file"]');
    await userEvent.upload(input as HTMLInputElement, file);
    expect(onSelect).toHaveBeenCalledExactlyOnceWith(file);
  });

  it('can offer the chooser as a button', async () => {
    const onSelect = vi.fn();
    const { container } = render(<FileButton label="Choose another file" onSelect={onSelect} />);
    expect(screen.getByRole('button', { name: 'Choose another file' })).toBeDefined();
    const file = new File(['{}'], 'release.area.json');
    const input = container.querySelector('input[type="file"]');
    await userEvent.upload(input as HTMLInputElement, file);
    expect(onSelect).toHaveBeenCalledExactlyOnceWith(file);
  });

  it('says in words that a file is refused', () => {
    render(<FileSummary name="a.json" detail="4 KB" isInvalid invalidLabel="Refused" />);
    expect(screen.getByText('Refused')).toBeDefined();
  });

  it('refuses a dropped file that `accept` leaves out', async () => {
    const onSelect = vi.fn();
    const onReject = vi.fn();
    render(
      <FileDrop
        label="Drop a file"
        hint="or click"
        accept={['.json', 'image/*']}
        onSelect={onSelect}
        onReject={onReject}
      />,
    );
    const drop = async (file: File) => {
      const target = screen.getByText('Drop a file');
      const dataTransfer = {
        types: ['Files'],
        items: [{ kind: 'file', type: file.type, getAsFile: () => file }],
        files: [file],
        dropEffect: 'none',
        effectAllowed: 'all',
        getData: () => '',
      };
      fireEvent.dragEnter(target, { dataTransfer });
      fireEvent.dragOver(target, { dataTransfer });
      await act(async () => {
        fireEvent.drop(target, { dataTransfer });
      });
    };
    const exe = new File(['x'], 'run.exe', { type: 'application/x-msdownload' });
    await drop(exe);
    expect(onReject).toHaveBeenCalledExactlyOnceWith(exe);
    expect(onSelect).not.toHaveBeenCalled();
    const json = new File(['{}'], 'a.JSON', { type: '' });
    await drop(json);
    expect(onSelect).toHaveBeenCalledExactlyOnceWith(json);
  });
});
