import type { ReactNode } from 'react';
import styles from '@/components/Alert.module.css';

interface AlertProps {
  children: ReactNode;
}

/** Error about a whole form or page, read out by screen readers as soon as it appears. */
export function Alert({ children }: AlertProps) {
  return (
    <div role="alert" className={styles.alert}>
      <span aria-hidden="true">⚠</span>
      <div>{children}</div>
    </div>
  );
}
