import { Button, StepConnector } from '@area/ui';
import { Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface AddReactionProps {
  /** Says where the reaction goes. It must contain the visible text of the last button. */
  label: string;
  isLast: boolean;
  onPress: () => void;
}

/** Neck below a step, with the button that adds a reaction there. */
export function AddReaction({ label, isLast, onPress }: AddReactionProps) {
  const { t } = useTranslation();

  if (!isLast) return <StepConnector insertLabel={label} onInsert={onPress} />;
  return (
    <>
      <StepConnector isShort />
      <div className="relative z-[2]">
        <Button
          variant="ink"
          size="sm"
          icon={Plus}
          label={t('builder.add.default')}
          aria-label={label}
          onPress={onPress}
        />
      </div>
    </>
  );
}
