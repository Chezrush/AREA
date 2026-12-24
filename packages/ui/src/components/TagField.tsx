import { type ClipboardEvent, type KeyboardEvent, useId, useRef, useState } from 'react';
import { Chip } from './Chip';
import { FieldMessage, fieldBox, fieldInput } from './field';

/** Props of {@link TagField}. */
export interface TagFieldProps {
  label: string;
  /** Help written under the control. */
  hint?: string;
  /** What is wrong and how to fix it. The field is invalid while it is set. */
  error?: string;
  values: readonly string[];
  onChange: (values: string[]) => void;
  /** Names the button that removes a value, such as "Remove lea@example.com". */
  removeLabel: (value: string) => string;
  placeholder?: string;
  type?: 'text' | 'email';
  isDisabled?: boolean;
}

/** Several short values typed one after the other, such as addresses. Enter or a comma adds one. */
export function TagField({
  label,
  hint,
  error,
  values,
  onChange,
  removeLabel,
  placeholder,
  type = 'text',
  isDisabled = false,
}: TagFieldProps) {
  const id = useId();
  const [draft, setDraft] = useState('');
  const input = useRef<HTMLInputElement>(null);

  const add = (text: string) => {
    const added = text
      .split(/[,;\r\n\t]/)
      .map((value) => value.trim())
      .filter((value, index, all) => value !== '' && all.indexOf(value) === index)
      .filter((value) => !values.includes(value));
    if (added.length > 0) onChange([...values, ...added]);
    setDraft('');
  };

  // A single-line input drops the line breaks of a pasted list: read it before that.
  const onPaste = (event: ClipboardEvent<HTMLInputElement>) => {
    const text = event.clipboardData.getData('text');
    if (!/[,;\r\n\t]/.test(text)) return;
    event.preventDefault();
    // An email input has no selection to read: the paste then goes at the end.
    const start = event.currentTarget.selectionStart ?? draft.length;
    const end = event.currentTarget.selectionEnd ?? start;
    add(draft.slice(0, start) + text + draft.slice(end));
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === 'Enter' && draft.trim() !== '') {
      event.preventDefault();
      add(draft);
    }
    if (event.key === 'Backspace' && draft === '' && values.length > 0) {
      onChange(values.slice(0, -1));
    }
  };

  const notes = [hint !== undefined && `${id}-hint`, error !== undefined && `${id}-error`]
    .filter(Boolean)
    .join(' ');

  return (
    <div className="flex min-w-0 flex-col gap-[7px]">
      <label htmlFor={id} className="type-label text-ink">
        {label}
      </label>
      <div className={`${fieldBox} flex-wrap gap-[6px] py-2`}>
        {values.map((value) =>
          isDisabled ? (
            <Chip key={value} label={value} variant="field" />
          ) : (
            <Chip
              key={value}
              label={value}
              variant="field"
              removeLabel={removeLabel(value)}
              onRemove={() => {
                onChange(values.filter((other) => other !== value));
                // Its button leaves with it: the focus goes back to the input.
                input.current?.focus();
              }}
            />
          ),
        )}
        <input
          ref={input}
          id={id}
          type={type}
          value={draft}
          disabled={isDisabled}
          {...(placeholder !== undefined && { placeholder })}
          {...(notes !== '' && { 'aria-describedby': notes })}
          {...(error !== undefined && { 'aria-invalid': true })}
          onPaste={onPaste}
          // A comma ends a value.
          onChange={(event) =>
            /[,;]/.test(event.target.value) ? add(event.target.value) : setDraft(event.target.value)
          }
          onKeyDown={onKeyDown}
          onBlur={() => draft.trim() !== '' && add(draft)}
          className={`${fieldInput} min-h-target flex-[1_1_160px]`}
        />
      </div>
      <FieldMessage id={id} hint={hint} error={error} />
    </div>
  );
}
