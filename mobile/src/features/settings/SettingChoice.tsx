import {
  Dialog,
  DialogButton,
  Icon,
  ListRow,
  Menu,
  RadioGroup,
  ServiceDrop,
} from '@area/ui-native';
import type { LucideIcon } from 'lucide-react-native';
import { type ReactElement, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Platform } from 'react-native';

/** The mark of a row: iOS puts it in a drop, Android draws it bare. */
export function Lead({ icon }: { icon: LucideIcon }) {
  return Platform.OS === 'ios' ? (
    <ServiceDrop mark="" icon={icon} size="sm" />
  ) : (
    <Icon icon={icon} />
  );
}

/** A setting with a few values. */
export interface Setting {
  icon: LucideIcon;
  label: string;
  options: readonly { id: string; label: string }[];
  value: string;
  onChange: (id: string) => void;
}

/** The row of a setting: a menu opens next to it on iOS; on Android it asks for its dialog. */
export function SettingRow({ setting, onAsk }: { setting: Setting; onAsk: () => void }) {
  const { icon, label, options, value, onChange } = setting;
  const current = options.find((option) => option.id === value)?.label ?? value;
  if (Platform.OS === 'android') {
    return (
      <ListRow title={label} subtitle={current} leading={<Lead icon={icon} />} onPress={onAsk} />
    );
  }
  return (
    <Menu
      trigger={
        <MenuRow
          line={(press) => (
            <ListRow title={label} value={current} leading={<Lead icon={icon} />} {...press} />
          )}
        />
      }
      items={options.map((option) => ({ ...option, isSelected: option.id === value }))}
      onAction={onChange}
    />
  );
}

/** The row a Menu opens from: the menu hands its press to it. */
function MenuRow({
  line,
  onPress,
}: {
  line: (press: { onPress?: () => void }) => ReactElement;
  onPress?: () => void;
}) {
  return line(onPress ? { onPress } : {});
}

/** The dialog of an Android setting. Put it outside the lists, at the root of the screen. */
export function SettingDialog({ setting, onClose }: { setting: Setting; onClose: () => void }) {
  const { t } = useTranslation();
  const [draft, setDraft] = useState(setting.value);

  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => {
        if (!isOpen) onClose();
      }}
      title={setting.label}
      actions={
        <>
          <DialogButton label={t('settings.cancel.default')} onPress={onClose} />
          <DialogButton
            label={t('settings.ok.default')}
            isStrong
            onPress={() => {
              setting.onChange(draft);
              onClose();
            }}
          />
        </>
      }
    >
      <RadioGroup
        label={setting.label}
        isLabelVisible={false}
        options={setting.options}
        value={draft}
        onChange={setDraft}
      />
    </Dialog>
  );
}
