import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import styles from '@/features/builder/AddButton.module.css';

interface AddButtonProps {
  label?: string;
  onPress: () => void;
  children: ReactNode;
}

/** Round "+" button of the builder, with or without a text. */
export function AddButton({ label, onPress, children }: AddButtonProps) {
  return (
    <Button className={styles.add} onPress={onPress} {...(label && { 'aria-label': label })}>
      <span aria-hidden="true">+</span>
      {children}
    </Button>
  );
}
