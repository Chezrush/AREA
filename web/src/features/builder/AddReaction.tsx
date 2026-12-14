import { useTranslation } from 'react-i18next';
import { AddButton } from '@/features/builder/AddButton';
import styles from '@/features/builder/AddReaction.module.css';

interface AddReactionProps {
  /** Says where the reaction goes. It must contain the visible text of the last button. */
  label: string;
  isLast: boolean;
  onPress: () => void;
}

/** Line below a step, with the button that adds a reaction there. */
export function AddReaction({ label, isLast, onPress }: AddReactionProps) {
  const { t } = useTranslation();

  return (
    <div className={`${styles.line} ${isLast ? '' : styles.linked}`}>
      <AddButton label={label} onPress={onPress}>
        {isLast && t('builder.add.default')}
      </AddButton>
    </div>
  );
}
