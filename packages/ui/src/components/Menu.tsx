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
      <Popover className="min-w-[300px] max-w-[calc(100vw-24px)] rounded-[26px] border border-line bg-surface p-2 text-ink shadow-float motion-safe:animate-eclot motion-safe:[animation-timing-function:var(--area-m-ressort-vif)]!">
        <AriaMenu onAction={(key) => onAction(String(key))} className="outline-none">
          {items.map((item) => (
            <MenuItem
              key={item.id}
              id={item.id}
              textValue={item.label}
              isDisabled={item.isDisabled ?? false}
              className={`flex min-h-[52px] cursor-pointer items-center gap-3 rounded-[18px] px-[10px] type-label font-semibold transition-[transform,scale,background-color] disabled:cursor-not-allowed disabled:opacity-55 focus:bg-s2 focus-visible:-outline-offset-3 motion-safe:pressed:scale-[0.97] ${item.isDanger ? 'text-danger' : ''}`}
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
