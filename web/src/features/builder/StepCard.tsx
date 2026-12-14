import type { ReactNode } from 'react';
import styles from '@/features/builder/StepCard.module.css';

interface StepCardProps {
  id: string;
  title: string;
  children: ReactNode;
  actions?: ReactNode;
}

/** A step of the workflow. Its title can receive focus, under the id `step-<id>`. */
export function StepCard({ id, title, children, actions }: StepCardProps) {
  return (
    <section className={styles.card} aria-labelledby={`step-${id}`}>
      <h2 id={`step-${id}`} tabIndex={-1} className={styles.title}>
        {title}
      </h2>
      {children}
      {actions && <div className={styles.actions}>{actions}</div>}
    </section>
  );
}
