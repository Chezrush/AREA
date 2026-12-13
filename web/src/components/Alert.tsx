import type { ReactNode } from 'react';
import styles from '@/components/Alert.module.css';

/** Props of {@link Alert}. */
export interface AlertProps {
  /** Translated message: what went wrong, and what to do next. */
  children: ReactNode;
}

/**
 * Error that concerns a whole form or page, not one field. Render it only when there is an error:
 * screen readers read it out as soon as it appears.
 */
export function Alert({ children }: AlertProps) {
  return (
    <div role="alert" className={styles.alert}>
      <span aria-hidden="true">⚠</span>
      <div>{children}</div>
    </div>
  );
}
