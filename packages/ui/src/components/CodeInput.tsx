import { CircleAlert } from 'lucide-react';
import { useId, useRef } from 'react';
import { Icon } from './Icon';

/** Props of {@link CodeInput}. */
export interface CodeInputProps {
  /** Names the group of boxes. */
  label: string;
  /** Name of one box, such as "Digit {index}". */
  digitLabel: (index: number) => string;
  /** The digits typed so far. */
  value: string;
  onChange: (value: string) => void;
  /** Number of digits. 6 by default. */
  length?: number;
  error?: string;
  isDisabled?: boolean;
}

/** A short code of digits, one box each. A whole code can be pasted. */
export function CodeInput({
  label,
  digitLabel,
  value,
  onChange,
  length = 6,
  error,
  isDisabled = false,
}: CodeInputProps) {
  const id = useId();
  const boxes = useRef<(HTMLInputElement | null)[]>([]);
  const focus = (index: number) => boxes.current[Math.max(0, Math.min(index, length - 1))]?.focus();

  // What is typed or pasted in one box fills the boxes from there.
  const write = (index: number, typed: string) => {
    const digits = typed.replace(/\D/g, '');
    if (digits === '') return;
    // A whole code, pasted or filled in, starts at the first box.
    const start = digits.length >= length ? 0 : Math.min(index, value.length);
    const next = (value.slice(0, start) + digits + value.slice(start + digits.length)).slice(
      0,
      length,
    );
    onChange(next);
    focus(start + digits.length);
  };

  return (
    <fieldset disabled={isDisabled} {...(error !== undefined && { 'aria-describedby': id })}>
      <legend className="sr-only">{label}</legend>
      <div className="flex justify-between gap-2">
        {Array.from({ length }, (_, index) => (
          <input
            // biome-ignore lint/suspicious/noArrayIndexKey: the boxes are positions.
            key={index}
            ref={(box) => {
              boxes.current[index] = box;
            }}
            aria-label={digitLabel(index + 1)}
            aria-invalid={error !== undefined}
            inputMode="numeric"
            autoComplete={index === 0 ? 'one-time-code' : 'off'}
            value={value[index] ?? ''}
            onFocus={(event) => event.target.select()}
            onPaste={(event) => {
              event.preventDefault();
              write(index, event.clipboardData.getData('text/plain'));
            }}
            onChange={(event) => {
              const old = value[index] ?? '';
              const typed = event.target.value;
              if (typed === '') onChange(value.slice(0, index) + value.slice(index + 1));
              // A digit added to a full box replaces it.
              else write(index, old && typed.length === 2 ? typed.replace(old, '') || old : typed);
            }}
            onKeyDown={(event) => {
              // A digit always replaces what the box holds, whatever is selected in it.
              if (/^\d$/.test(event.key) && !event.ctrlKey && !event.metaKey && !event.altKey) {
                event.preventDefault();
                write(index, event.key);
              } else if (event.key === 'Backspace' && !value[index] && index > 0) {
                event.preventDefault();
                onChange(value.slice(0, index - 1));
                focus(index - 1);
              } else if (event.key === 'ArrowLeft') {
                event.preventDefault();
                focus(index - 1);
              } else if (event.key === 'ArrowRight') {
                event.preventDefault();
                focus(index + 1);
              }
            }}
            className="h-[60px] w-full max-w-[52px] min-w-0 rounded-[16px] bg-s2 text-center text-[1.5rem] leading-none font-bold text-ink focus-visible:outline-[2.5px] focus-visible:-outline-offset-[2.5px] focus-visible:outline-ink disabled:opacity-55 aria-invalid:border-2 aria-invalid:border-danger"
          />
        ))}
      </div>
      {error !== undefined && (
        <p id={id} role="alert" className="mt-2 flex items-start gap-[7px] type-label text-danger">
          <Icon icon={CircleAlert} size="sm" />
          <span>{error}</span>
        </p>
      )}
    </fieldset>
  );
}
