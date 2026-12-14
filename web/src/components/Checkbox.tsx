import { Checkbox as AriaCheckbox } from 'react-aria-components';
import styles from '@/components/Checkbox.module.css';

interface CheckboxProps {
  children: string;
  isSelected: boolean;
  onChange: (isSelected: boolean) => void;
}

/** Box to tick, with its label. */
export function Checkbox({ children, isSelected, onChange }: CheckboxProps) {
  return (
    <AriaCheckbox className={styles.checkbox} isSelected={isSelected} onChange={onChange}>
      <span aria-hidden="true" className={styles.box}>
        {isSelected && '✓'}
      </span>
      {children}
    </AriaCheckbox>
  );
}
