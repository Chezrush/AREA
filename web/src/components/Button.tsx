import { Button as AriaButton, type ButtonProps as AriaButtonProps } from 'react-aria-components';
import styles from '@/components/Button.module.css';

interface ButtonProps
  extends Pick<AriaButtonProps, 'aria-label' | 'id' | 'isPending' | 'onPress' | 'type'> {
  children: string;
  pendingLabel?: string;
  variant?: 'primary' | 'secondary';
}

/** Button, primary by default. While pending it ignores presses but keeps keyboard focus. */
export function Button({ children, pendingLabel, variant = 'primary', ...button }: ButtonProps) {
  return (
    <AriaButton {...button} className={`${styles.button} ${styles[variant]}`}>
      {({ isPending }) => (isPending && pendingLabel) || children}
    </AriaButton>
  );
}
