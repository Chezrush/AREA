import { Link } from 'react-router';
import styles from '@/components/Button.module.css';

interface ButtonLinkProps {
  to: string;
  children: string;
}

/** Link to the main action of a page, drawn as a primary button. */
export function ButtonLink({ to, children }: ButtonLinkProps) {
  return (
    <Link to={to} className={`${styles.button} ${styles.primary} ${styles.link}`}>
      {children}
    </Link>
  );
}
