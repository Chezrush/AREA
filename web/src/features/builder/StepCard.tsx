import type { ReactNode } from 'react';
import styles from '@/features/builder/StepCard.module.css';

interface StepCardProps {
  id: string;
  title: string;
  level?: 2 | 3;
  children: ReactNode;
  actions?: ReactNode;
}

/** A step of the workflow. Its title can receive focus, under the id `step-<id>`. */
export function StepCard({ id, title, level = 2, children, actions }: StepCardProps) {
  const Heading = `h${level}` as const;

  return (
    <section className={styles.card} aria-labelledby={`step-${id}`}>
      <Heading id={`step-${id}`} tabIndex={-1} className={styles.title}>
        {title}
      </Heading>
      {children}
      {actions && <div className={styles.actions}>{actions}</div>}
    </section>
  );
}
