import { CircleAlert } from 'lucide-react';
import { FieldError, Label, Text } from 'react-aria-components';
import { Icon } from './Icon';

/** The parts shared by the fields. They are not part of the public API. */
export const fieldRoot = 'flex min-w-0 flex-col gap-2';

export const fieldBox = [
  'flex min-h-7 min-w-0 items-center gap-2 rounded-field border border-edge bg-surface px-4',
  'text-ink hover:border-ink',
  'has-[input:focus-visible,textarea:focus-visible]:outline-3 has-[input:focus-visible,textarea:focus-visible]:outline-offset-3',
  'has-[input:focus-visible,textarea:focus-visible]:outline-accent',
  'has-[[aria-invalid=true]]:border-2 has-[[aria-invalid=true]]:border-danger',
  'has-[input:disabled,textarea:disabled]:border-line has-[input:disabled,textarea:disabled]:bg-s2',
  'has-[input:disabled,textarea:disabled]:text-ink-2',
].join(' ');

export const fieldInput =
  'min-w-0 flex-1 bg-transparent type-body outline-none focus-visible:outline-none placeholder:text-ink-2';

/** Props every field has around its control. */
export interface FieldTextProps {
  label: string;
  /** Help written under the control. */
  hint?: string;
  /** What is wrong and how to fix it. The field is invalid while it is set. */
  error?: string;
}

export function FieldLabel({ label }: { label: string }) {
  return <Label className="type-label text-ink">{label}</Label>;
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
      <FieldError className="flex items-start gap-2 type-label text-danger">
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
