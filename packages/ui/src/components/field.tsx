import { CircleAlert } from 'lucide-react';
import { FieldError, Label, Text } from 'react-aria-components';
import { Icon } from './Icon';

/** The parts shared by the fields. They are not part of the public API. */
export const fieldRoot = 'flex min-w-0 flex-col gap-[7px]';

/*
 * The border of a field is an outline drawn inwards: it thickens without moving the content, and
 * it stays in forced colours, where a box shadow is dropped.
 */
const fieldFrame = [
  'min-h-[52px] min-w-0 rounded-[18px] bg-surface px-4 text-ink [corner-shape:superellipse(1.4)]',
  'outline-solid outline-1 -outline-offset-1 outline-edge',
  '[transition:outline-color_var(--area-m-2)_var(--area-m-sortie)]',
].join(' ');

export const fieldBox = [
  'flex items-center gap-[10px]',
  fieldFrame,
  'hover:outline-ink',
  'has-[input:focus-visible,textarea:focus-visible]:outline-[2.5px] has-[input:focus-visible,textarea:focus-visible]:-outline-offset-[2.5px]',
  'has-[input:focus-visible,textarea:focus-visible]:outline-ink',
  // In error the frame stays red, and focus adds the ink ring around it.
  'has-[[aria-invalid=true]]:outline-danger has-[[aria-invalid=true]]:shadow-[inset_0_0_0_2px_var(--area-danger)]',
  'has-[[aria-invalid=true]]:has-[input:focus-visible,textarea:focus-visible]:outline-3',
  'has-[[aria-invalid=true]]:has-[input:focus-visible,textarea:focus-visible]:outline-offset-3',
  'has-[[aria-invalid=true]]:has-[input:focus-visible,textarea:focus-visible]:outline-ink',
  'motion-safe:has-[[aria-invalid=true]]:animate-secoue',
  'has-[input:disabled,textarea:disabled]:bg-s2 has-[input:disabled,textarea:disabled]:text-ink-2',
  'has-[input:disabled,textarea:disabled]:outline-line',
].join(' ');

/** The same frame for a field that is a button, as a Select. */
export const fieldButton = (isInvalid: boolean) =>
  [
    'flex cursor-pointer items-center gap-[10px] text-left type-body',
    fieldFrame,
    'disabled:cursor-not-allowed disabled:bg-s2 disabled:text-ink-2 disabled:outline-line',
    isInvalid
      ? 'shadow-[inset_0_0_0_2px_var(--area-danger)] outline-danger focus-visible:outline-3 focus-visible:outline-offset-3 focus-visible:outline-ink motion-safe:animate-secoue'
      : 'hover:outline-ink focus-visible:outline-[2.5px] focus-visible:-outline-offset-[2.5px] focus-visible:outline-ink',
  ].join(' ');

export const fieldInput =
  'min-h-[50px] min-w-0 flex-1 text-ellipsis bg-transparent type-body outline-none focus-visible:outline-none placeholder:text-ink-2';

/** Props every field has around its control. */
export interface FieldTextProps {
  label: string;
  /** Help written under the control. */
  hint?: string | undefined;
  /** What is wrong and how to fix it. The field is invalid while it is set. */
  error?: string | undefined;
}

export function FieldLabel({ label, isHidden = false }: { label: string; isHidden?: boolean }) {
  return <Label className={isHidden ? 'sr-only' : 'type-label text-ink'}>{label}</Label>;
}

export function FieldNotes({
  hint,
  error,
}: {
  hint?: string | undefined;
  error?: string | undefined;
}) {
  return (
    <>
      {hint !== undefined && (
        <Text slot="description" className="type-caption text-ink-2">
          {hint}
        </Text>
      )}
      <FieldError className="flex items-start gap-[7px] type-label text-danger">
        {error !== undefined && (
          <>
            <Icon icon={CircleAlert} size="sm" />
            <span>{error}</span>
          </>
        )}
      </FieldError>
    </>
  );
}

/** The notes of a control that react-aria does not label: it points to them by these ids. */
export function FieldMessage({
  id,
  hint,
  error,
}: {
  id: string;
  hint?: string | undefined;
  error?: string | undefined;
}) {
  return (
    <>
      {hint !== undefined && (
        <p id={`${id}-hint`} className="type-caption text-ink-2">
          {hint}
        </p>
      )}
      {error !== undefined && (
        <p id={`${id}-error`} className="flex items-start gap-[7px] type-label text-danger">
          <Icon icon={CircleAlert} size="sm" />
          <span>{error}</span>
        </p>
      )}
    </>
  );
}
