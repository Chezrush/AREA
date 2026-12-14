import { Header, Menu, MenuItem, MenuSection, MenuTrigger, Popover } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { Button } from '@/components/Button';
import type { SelectGroup } from '@/components/Select';
import list from '@/components/Select.module.css';

interface ReferencePickerProps {
  /** Name of the field that gets the reference. */
  field: string;
  groups: SelectGroup[];
  onPick: (reference: string) => void;
}

/** Button that lists the data of the earlier steps, and gives the reference to the picked one. */
export function ReferencePicker({ field, groups, onPick }: ReferencePickerProps) {
  const { t } = useTranslation();

  return (
    <MenuTrigger>
      <Button variant="secondary" aria-label={t('builder.reference.label', { field })}>
        {t('builder.reference.default')}
      </Button>
      <Popover placement="bottom start" className={list.popover}>
        <Menu className={list.list} onAction={(reference) => onPick(String(reference))}>
          {groups.map(({ id, name, options }) => (
            <MenuSection key={id} id={id}>
              <Header className={list.group}>{name}</Header>
              {options.map((option) => (
                <MenuItem key={option.id} id={option.id} className={list.option}>
                  {option.name}
                </MenuItem>
              ))}
            </MenuSection>
          ))}
        </Menu>
      </Popover>
    </MenuTrigger>
  );
}
