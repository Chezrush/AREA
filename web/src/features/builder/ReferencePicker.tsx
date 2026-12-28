import { Menu, type OptionGroup, ToolButton } from '@area/ui';
import { Braces } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface ReferencePickerProps {
  /** Name of the field that gets the reference. */
  field: string;
  groups: OptionGroup[];
  onPick: (reference: string) => void;
}

/** Button that lists the data of the earlier steps, and gives the reference to the picked one. */
export function ReferencePicker({ field, groups, onPick }: ReferencePickerProps) {
  const { t } = useTranslation();

  return (
    <Menu
      trigger={<ToolButton icon={Braces} label={t('builder.reference.default')} context={field} />}
      groups={groups.map(({ id, label, options }) => ({ id, label, items: options }))}
      onAction={onPick}
    />
  );
}
