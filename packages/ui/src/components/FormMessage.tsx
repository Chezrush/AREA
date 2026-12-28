import { CircleAlert, CircleCheck } from 'lucide-react';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const message = tv({
  base: 'flex items-start gap-[14px] rounded-card px-[20px] py-[18px] text-ink type-body [corner-shape:superellipse(1.4)]',
  variants: {
    kind: {
      error: 'bg-danger-soft',
      success: 'bg-success-soft',
    },
  },
});

/** Props of {@link FormMessage}. */
export interface FormMessageProps {
  children: string;
  kind?: 'error' | 'success';
  /** False inside a region of the page that already announces what appears in it. */
  isAnnounced?: boolean;
}

/** The result of sending a whole form. It is announced when it appears. */
export function FormMessage({ children, kind = 'error', isAnnounced = true }: FormMessageProps) {
  const role = kind === 'error' ? 'alert' : 'status';
  return (
    <p {...(isAnnounced && { role })} className={message({ kind })}>
      <span
        className={kind === 'error' ? 'flex pt-[2px] text-danger' : 'flex pt-[2px] text-success'}
      >
        <Icon icon={kind === 'error' ? CircleAlert : CircleCheck} />
      </span>
      <span>{children}</span>
    </p>
  );
}
