import { Check, Copy, Link as LinkIcon } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from 'react-aria-components';
import { Icon } from './Icon';
import { TextField } from './TextField';

/** How long the button says that the value is copied. */
const COPIED_MS = 2000;

/** Props of {@link CopyField}. */
export interface CopyFieldProps {
  label: string;
  value: string;
  copyLabel: string;
  /** Replaces the label of the button once the value is copied. */
  copiedLabel: string;
  hint?: string;
}

/** A value to take away, such as a public link: read only, with a button that copies it. */
export function CopyField({ label, value, copyLabel, copiedLabel, hint }: CopyFieldProps) {
  const [copied, setCopied] = useState<string>();
  const isCopied = copied === value;
  useEffect(() => {
    if (copied === undefined) return;
    const timer = setTimeout(() => setCopied(undefined), COPIED_MS);
    return () => clearTimeout(timer);
  }, [copied]);
  return (
    <TextField
      label={label}
      value={value}
      isReadOnly
      icon={LinkIcon}
      {...(hint !== undefined && { hint })}
      action={
        <Button
          onPress={async () => {
            // A missing or refused clipboard leaves the label: the value can still be selected.
            try {
              await navigator.clipboard.writeText(value);
              setCopied(value);
            } catch {
              setCopied(undefined);
            }
          }}
          className="inline-flex min-h-target shrink-0 cursor-pointer items-center gap-2 rounded-full px-2 type-label font-bold motion-safe:pressed:scale-95"
        >
          <Icon icon={isCopied ? Check : Copy} size="sm" />
          <span aria-live="polite">{isCopied ? copiedLabel : copyLabel}</span>
        </Button>
      }
    />
  );
}
