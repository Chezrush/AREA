import {
  type ClipboardEvent,
  type KeyboardEvent,
  memo,
  type ReactNode,
  type Ref,
  useId,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { FieldMessage } from './field';
import { ValuePill } from './ValuePill';

/** A piece of the content of a {@link RichField}: text, or the reference to a value. */
export type RichPart = string | { ref: string };

/** How one reference is shown. */
export interface RichReference {
  /** The name of the value for a person, such as "Version". */
  label: string;
  /** A small ServiceDrop of the step that gives the value. */
  mark?: ReactNode;
  /** The reference no longer points to a value. */
  error?: boolean;
}

/** What a parent can ask of a {@link RichField}. */
export interface RichFieldHandle {
  /** Puts a value at the caret, or at the end when the field never had the focus. */
  insert: (ref: string) => void;
}

/** Props of {@link RichField}. */
export interface RichFieldProps {
  label: string;
  /** Help written under the control. */
  hint?: string;
  /** What is wrong and how to fix it. The field is invalid while it is set. */
  error?: string;
  value: readonly RichPart[];
  onChange: (value: RichPart[]) => void;
  /** Every reference the value may hold, by its id. */
  references: Readonly<Record<string, RichReference>>;
  /** Read after a pill whose reference is missing or in error, such as "missing value". */
  missingLabel: string;
  placeholder?: string;
  /** Several lines of text. Without it Enter adds nothing. */
  isMultiline?: boolean;
  isDisabled?: boolean;
  /** A control at the end of the label line, such as a ToolButton that inserts a value. */
  labelAction?: ReactNode;
  ref?: Ref<RichFieldHandle>;
}

const isReference = (node: Node): node is HTMLElement =>
  node instanceof HTMLElement && node.dataset.ref !== undefined;

/** Reads back what the browser made of the editable box. */
function readParts(root: Node): RichPart[] {
  const parts: RichPart[] = [];
  const addText = (text: string) => {
    const last = parts.at(-1);
    if (typeof last === 'string') parts[parts.length - 1] = last + text;
    else if (text !== '') parts.push(text);
  };
  const walk = (node: Node) => {
    for (const child of node.childNodes) {
      if (child.nodeType === Node.TEXT_NODE) {
        addText((child.textContent ?? '').replaceAll('\u00a0', ' '));
      } else if (isReference(child)) {
        parts.push({ ref: child.dataset.ref ?? '' });
      } else if (child.nodeName === 'BR') {
        // Browsers keep a last <br> to hold the caret: it is not a line of the value.
        if (child !== root.lastChild && child.nextSibling) addText('\n');
      } else {
        walk(child);
      }
    }
  };
  walk(root);
  return parts;
}

function Parts({
  parts,
  references,
  missingLabel,
}: Pick<RichFieldProps, 'references' | 'missingLabel'> & { parts: readonly RichPart[] }) {
  const last = parts.at(-1);
  const pieces = parts.map((part, index) => {
    // The parts never move while this tree lives: an edit from outside mounts a new one.
    const key = `${index}`;
    if (typeof part === 'string') return <span key={key}>{part}</span>;
    const reference = references[part.ref];
    const mark = reference?.mark;
    return (
      <span key={key} data-ref={part.ref} contentEditable={false} className="mx-[3px] select-all">
        <ValuePill
          label={reference?.label ?? part.ref}
          {...(mark !== undefined && { mark })}
          error={reference === undefined || reference.error === true}
          errorLabel={missingLabel}
        />
      </span>
    );
  });
  return (
    <>
      {pieces}
      {/* Without it the browser does not show the empty last line. */}
      {typeof last === 'string' && last.endsWith('\n') && <br />}
    </>
  );
}

// The browser owns the content while the user types: React must not render it again.
const Content = memo(Parts, () => true);

const signature = (value: readonly RichPart[], references: RichFieldProps['references']): string =>
  JSON.stringify(
    value.map((part) =>
      typeof part === 'string'
        ? part
        : [part.ref, references[part.ref]?.label, references[part.ref]?.error],
    ),
  );

const box = [
  'min-h-[52px] min-w-0 cursor-text rounded-[18px] bg-surface px-[14px] py-[10px] text-ink [corner-shape:superellipse(1.4)]',
  'type-body leading-[2] whitespace-pre-wrap [overflow-wrap:anywhere]',
  'outline-solid outline-1 -outline-offset-1 outline-edge hover:outline-ink',
  'focus-visible:outline-[2.5px] focus-visible:-outline-offset-[2.5px] focus-visible:outline-ink',
  'aria-invalid:shadow-[inset_0_0_0_2px_var(--area-danger)] aria-invalid:outline-danger',
  'aria-invalid:focus-visible:outline-3 aria-invalid:focus-visible:outline-offset-3 aria-invalid:focus-visible:outline-ink',
  'aria-disabled:cursor-not-allowed aria-disabled:bg-s2 aria-disabled:text-ink-2 aria-disabled:outline-line',
  'data-empty:before:pointer-events-none data-empty:before:text-ink-2 data-empty:before:content-[attr(data-placeholder)]',
].join(' ');

/** A text field that also holds values taken from earlier steps, each shown as a pill. */
export function RichField({
  label,
  hint,
  error,
  value,
  onChange,
  references,
  missingLabel,
  placeholder,
  isMultiline = false,
  isDisabled = false,
  labelAction,
  ref,
}: RichFieldProps) {
  const id = useId();
  const editor = useRef<HTMLDivElement>(null);
  const caret = useRef<Range | null>(null);
  const [shown, setShown] = useState(() => ({ revision: 0, parts: value }));
  const known = useRef(signature(value, references));
  /** Which pill the caret must follow once the inserted value is drawn. */
  const inserted = useRef<number | null>(null);
  const current = signature(value, references);
  // A value that did not come from typing is drawn again from scratch.
  useLayoutEffect(() => {
    if (current === known.current) return;
    known.current = current;
    caret.current = null;
    setShown(({ revision }) => ({ revision: revision + 1, parts: value }));
  }, [current, value]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: it runs once the new tree is there.
  useLayoutEffect(() => {
    const root = editor.current;
    const pill = root?.querySelectorAll('[data-ref]')[inserted.current ?? -1];
    if (!root || !pill) return;
    inserted.current = null;
    root.focus();
    // An empty text node gives the caret a place after a pill that cannot be edited.
    const after = document.createTextNode('');
    pill.after(after);
    const range = document.createRange();
    range.setStart(after, 0);
    range.collapse(true);
    window.getSelection()?.removeAllRanges();
    window.getSelection()?.addRange(range);
    caret.current = range.cloneRange();
  }, [shown.revision]);

  const emit = () => {
    const root = editor.current;
    if (!root) return;
    const parts = readParts(root);
    known.current = signature(parts, references);
    root.toggleAttribute('data-empty', parts.length === 0);
    onChange(parts);
  };

  const rememberCaret = () => {
    const selection = window.getSelection();
    if (!selection || selection.rangeCount === 0) return;
    const range = selection.getRangeAt(0);
    if (editor.current?.contains(range.commonAncestorContainer)) caret.current = range.cloneRange();
  };

  const rangeAtCaret = (root: HTMLElement) => {
    if (caret.current && root.contains(caret.current.commonAncestorContainer)) return caret.current;
    const end = document.createRange();
    end.selectNodeContents(root);
    end.collapse(false);
    return end;
  };

  const typeText = (text: string) => {
    const root = editor.current;
    if (!root) return;
    const range = rangeAtCaret(root);
    range.deleteContents();
    const node = document.createTextNode(text);
    range.insertNode(node);
    range.setStartAfter(node);
    range.collapse(true);
    // A new line at the very end only shows with something after it.
    const rest = document.createRange();
    rest.selectNodeContents(root);
    rest.setStart(range.startContainer, range.startOffset);
    const tail = rest.cloneContents();
    if (text.endsWith('\n') && tail.textContent === '' && !tail.querySelector('br, [data-ref]')) {
      root.append(document.createElement('br'));
    }
    window.getSelection()?.removeAllRanges();
    window.getSelection()?.addRange(range);
    caret.current = range.cloneRange();
    emit();
  };

  useImperativeHandle(ref, () => ({
    insert(reference) {
      const root = editor.current;
      if (!root || isDisabled) return;
      // A marker at the caret says where the new pill goes among the parts.
      const range = rangeAtCaret(root);
      const marker = document.createElement('span');
      marker.dataset.ref = '';
      range.deleteContents();
      range.insertNode(marker);
      inserted.current = [...root.querySelectorAll('[data-ref]')].indexOf(marker);
      const parts = readParts(root).map((part) =>
        typeof part !== 'string' && part.ref === '' ? { ref: reference } : part,
      );
      marker.remove();
      // The parent gives the new value back, and it is drawn from scratch.
      onChange(parts);
    },
  }));

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== 'Enter') return;
    event.preventDefault();
    if (isMultiline) typeText('\n');
  };

  // Text only: pasted markup must not enter the field.
  const onPaste = (event: ClipboardEvent) => {
    event.preventDefault();
    const text = event.clipboardData.getData('text/plain');
    typeText(isMultiline ? text : text.replaceAll(/\s*\n\s*/g, ' '));
  };

  const notes = [hint !== undefined && `${id}-hint`, error !== undefined && `${id}-error`]
    .filter(Boolean)
    .join(' ');

  return (
    <div className="flex min-w-0 flex-col gap-[7px]">
      <div className="flex flex-wrap items-center justify-between gap-2">
        {/* biome-ignore lint/a11y/noStaticElementInteractions: a label of a box that is not an input only moves the focus, as a native label would. */}
        {/* biome-ignore lint/a11y/useKeyWithClickEvents: the box itself is reached with Tab. */}
        <span
          id={`${id}-label`}
          onClick={() => editor.current?.focus()}
          className="type-label text-ink"
        >
          {label}
        </span>
        {labelAction}
      </div>
      {/* biome-ignore lint/a11y/useSemanticElements: an input cannot hold pills. */}
      <div
        key={shown.revision}
        ref={editor}
        role="textbox"
        tabIndex={isDisabled ? -1 : 0}
        contentEditable={!isDisabled}
        suppressContentEditableWarning
        aria-labelledby={`${id}-label`}
        {...(notes !== '' && { 'aria-describedby': notes })}
        {...(error !== undefined && { 'aria-invalid': true })}
        {...(isDisabled && { 'aria-disabled': true })}
        aria-multiline={isMultiline}
        {...(placeholder !== undefined && {
          'aria-placeholder': placeholder,
          'data-placeholder': placeholder,
        })}
        {...(shown.parts.length === 0 && { 'data-empty': true })}
        onInput={emit}
        onKeyDown={onKeyDown}
        onPaste={onPaste}
        onDrop={(event) => event.preventDefault()}
        onBlur={rememberCaret}
        onKeyUp={rememberCaret}
        onMouseUp={rememberCaret}
        className={isMultiline ? `${box} min-h-[112px]` : box}
      >
        <Content parts={shown.parts} references={references} missingLabel={missingLabel} />
      </div>
      <FieldMessage id={id} hint={hint} error={error} />
    </div>
  );
}
