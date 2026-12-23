import { CircleAlert, CircleCheck } from 'lucide-react';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const message = tv({
  base: 'flex items-start gap-2 rounded-field px-4 py-3 type-label',
  variants: {
    kind: {
      error: 'bg-danger-soft text-danger',
      success: 'bg-success-soft text-success',
    },
  },
});

/** Props of {@link FormMessage}. */
export interface FormMessageProps {
  children: string;
  kind?: 'error' | 'success';
}

/** The result of sending a whole form. It is announced when it appears. */
export function FormMessage({ children, kind = 'error' }: FormMessageProps) {
  return (
    <p role={kind === 'error' ? 'alert' : 'status'} className={message({ kind })}>
      <Icon icon={kind === 'error' ? CircleAlert : CircleCheck} size="sm" />
      <span>{children}</span>
    </p>
  );
}
