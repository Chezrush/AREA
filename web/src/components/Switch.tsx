import { Switch as AriaSwitch } from 'react-aria-components';
import styles from '@/components/Switch.module.css';

interface SwitchProps {
  /** Says what the switch turns on. Read by screen readers, which add "on" or "off". */
  label: string;
  /** State of the switch, in text. */
  children: string;
  isSelected: boolean;
  isPending?: boolean;
  onChange: (isSelected: boolean) => void;
}

/** On and off switch, with its state in text. While pending it ignores presses but keeps focus. */
export function Switch({ label, children, isSelected, isPending = false, onChange }: SwitchProps) {
  return (
    <AriaSwitch
      aria-label={label}
      className={styles.switch}
      isSelected={isSelected}
      isReadOnly={isPending}
      onChange={onChange}
    >
      <span aria-hidden="true" className={styles.track} />
      <span aria-hidden="true">{children}</span>
    </AriaSwitch>
  );
}
