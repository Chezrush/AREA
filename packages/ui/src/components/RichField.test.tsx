import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { createRef, type Ref, useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { RichField, type RichFieldHandle, type RichFieldProps, type RichPart } from './RichField';

afterEach(cleanup);

const references = { version: { label: 'Version' } };

const show = (props: Partial<RichFieldProps> = {}) =>
  render(
    <RichField
      label="Message"
      value={['Version ', { ref: 'version' }]}
      onChange={() => {}}
      references={references}
      missingLabel="missing value"
      {...props}
    />,
  );

const box = () => screen.getByRole('textbox', { name: 'Message' });

function Controlled({
  onChange,
  forward,
}: {
  onChange: (value: RichPart[]) => void;
  forward: Ref<RichFieldHandle>;
}) {
  const [value, setValue] = useState<RichPart[]>(['New: ']);
  return (
    <RichField
      ref={forward}
      label="Message"
      value={value}
      onChange={(next) => {
        onChange(next);
        setValue(next);
      }}
      references={references}
      missingLabel="missing value"
    />
  );
}

describe('RichField', () => {
  it('shows each reference by its name, and says when it is missing', () => {
    show({ value: [{ ref: 'version' }, { ref: 'gone' }] });
    expect(box().textContent).toBe('Versiongonemissing value');
  });

  it('gives back the text and the references after typing', () => {
    const onChange = vi.fn();
    show({ onChange });
    box().append(' is out');
    fireEvent.input(box());
    expect(onChange).toHaveBeenCalledExactlyOnceWith(['Version ', { ref: 'version' }, ' is out']);
  });

  it('inserts a value at the end when it never had the focus', () => {
    const onChange = vi.fn();
    const ref = createRef<RichFieldHandle>();
    render(<Controlled onChange={onChange} forward={ref} />);
    act(() => ref.current?.insert('version'));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(['New: ', { ref: 'version' }]);
    expect(box().textContent).toBe('New: Version');
  });

  it('pastes text only', () => {
    const onChange = vi.fn();
    show({ value: [], onChange });
    fireEvent.paste(box(), { clipboardData: { getData: () => '<b>a</b>\nb' } });
    expect(onChange).toHaveBeenLastCalledWith(['<b>a</b> b']);
    expect(box().querySelector('b')).toBeNull();
  });

  it('draws a value that comes from outside', () => {
    const view = show();
    view.rerender(
      <RichField
        label="Message"
        value={['Reset']}
        onChange={() => {}}
        references={references}
        missingLabel="missing value"
      />,
    );
    expect(box().textContent).toBe('Reset');
  });

  it('is described by its error', () => {
    show({ error: 'Add a value' });
    expect(box().getAttribute('aria-invalid')).toBe('true');
    const id = box().getAttribute('aria-describedby') ?? '';
    expect(document.getElementById(id)?.textContent).toBe('Add a value');
  });

  it('keeps a filler after a new line at the end, so that the caret moves down', () => {
    const onChange = vi.fn();
    show({ value: ['One'], onChange, isMultiline: true });
    fireEvent.keyDown(box(), { key: 'Enter' });
    expect(onChange).toHaveBeenLastCalledWith(['One\n']);
    expect(box().lastChild?.nodeName).toBe('BR');
  });

  it('draws the filler for a value that ends with a new line', () => {
    show({ value: ['One\n'], isMultiline: true });
    expect(box().querySelector('br')).not.toBeNull();
  });

  it('gives the focus back with the caret after the inserted value', () => {
    const ref = createRef<RichFieldHandle>();
    render(<Controlled onChange={() => {}} forward={ref} />);
    act(() => ref.current?.insert('version'));
    expect(document.activeElement).toBe(box());
    const caret = window.getSelection()?.getRangeAt(0).startContainer;
    const before = caret?.previousSibling;
    expect(before instanceof HTMLElement && before.dataset.ref).toBe('version');
  });
});
