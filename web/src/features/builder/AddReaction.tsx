import { Button } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import styles from '@/features/builder/AddReaction.module.css';

interface AddReactionProps {
  /** Number of reactions before this place: 0 right after the trigger. */
  index: number;
  isLast: boolean;
  onPress: () => void;
}

/** Line below a step, with the button that adds a reaction there. */
export function AddReaction({ index, isLast, onPress }: AddReactionProps) {
  const { t } = useTranslation();
  const label = index === 0 ? t('builder.add.first') : t('builder.add.after', { position: index });

  return (
    <div className={styles.line}>
      <Button aria-label={label} className={styles.add} onPress={onPress}>
        <span aria-hidden="true">+</span>
        {isLast && t('builder.add.default')}
      </Button>
    </div>
  );
}
