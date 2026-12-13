import { Button as AriaButton, type ButtonProps as AriaButtonProps } from 'react-aria-components';
import styles from '@/components/Button.module.css';

/** Props of {@link Button}. Every text is already translated. */
export interface ButtonProps extends Pick<AriaButtonProps, 'isPending' | 'onPress' | 'type'> {
  /** Text of the button. */
  children: string;
  /** Text shown instead while `isPending` is true, such as "Logging in…". */
  pendingLabel?: string;
}

/**
 * Primary button. While pending it ignores presses, so a form is not sent twice, but it keeps
 * keyboard focus, which a disabled button would lose.
 */
export function Button({ children, pendingLabel, ...button }: ButtonProps) {
  return (
    <AriaButton {...button} className={styles.button}>
      {({ isPending }) => (isPending && pendingLabel) || children}
    </AriaButton>
  );
}
