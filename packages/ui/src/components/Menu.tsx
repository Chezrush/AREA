import type { LucideIcon } from 'lucide-react';
import type { ReactElement } from 'react';
import { Menu as AriaMenu, MenuItem, MenuTrigger, Popover } from 'react-aria-components';
import { Icon } from './Icon';

/** One command of a {@link Menu}. */
export interface MenuAction {
  id: string;
  label: string;
  icon?: LucideIcon;
  isDanger?: boolean;
  isDisabled?: boolean;
}

/** Props of {@link Menu}. */
export interface MenuProps {
  /** A Button or a ToolButton. It names the menu. */
  trigger: ReactElement;
  items: readonly MenuAction[];
  onAction: (id: string) => void;
}

/** Commands behind one control. */
export function Menu({ trigger, items, onAction }: MenuProps) {
  return (
    <MenuTrigger>
      {trigger}
      <Popover className="min-w-[12rem] rounded-field border border-line bg-surface p-1 text-ink shadow-float">
        <AriaMenu onAction={(key) => onAction(String(key))} className="outline-none">
          {items.map((item) => (
            <MenuItem
              key={item.id}
              id={item.id}
              textValue={item.label}
              isDisabled={item.isDisabled ?? false}
              className={`flex min-h-target cursor-pointer items-center gap-3 rounded-chip px-3 type-label disabled:cursor-not-allowed disabled:opacity-55 focus:bg-s2 ${item.isDanger ? 'text-danger' : ''}`}
            >
              {item.icon && <Icon icon={item.icon} size="sm" />}
              {item.label}
            </MenuItem>
          ))}
        </AriaMenu>
      </Popover>
    </MenuTrigger>
  );
}
