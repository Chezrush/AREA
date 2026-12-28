import type { LucideIcon } from 'lucide-react';
import type { ReactElement } from 'react';
import {
  Menu as AriaMenu,
  Header,
  MenuItem,
  MenuSection,
  MenuTrigger,
  Popover,
} from 'react-aria-components';
import { Icon } from './Icon';

/** One command of a {@link Menu}. */
export interface MenuAction {
  id: string;
  label: string;
  icon?: LucideIcon;
  isDanger?: boolean;
  isDisabled?: boolean;
}

/** Commands under a common title. */
export interface MenuGroup {
  id: string;
  label: string;
  items: readonly MenuAction[];
}

/** Props of {@link Menu}. */
export interface MenuProps {
  /** A Button or a ToolButton. It names the menu. */
  trigger: ReactElement;
  items?: readonly MenuAction[];
  /** Commands under titles, after `items`. */
  groups?: readonly MenuGroup[];
  onAction: (id: string) => void;
}

function Command({ item }: { item: MenuAction }) {
  return (
    <MenuItem
      id={item.id}
      textValue={item.label}
      isDisabled={item.isDisabled ?? false}
      className={`flex min-h-[52px] cursor-pointer items-center gap-3 rounded-[18px] px-[10px] type-label font-semibold transition-[transform,scale,background-color] disabled:cursor-not-allowed disabled:opacity-55 focus:bg-s2 focus-visible:-outline-offset-3 motion-safe:pressed:scale-[0.97] ${item.isDanger ? 'text-danger' : ''}`}
    >
      {item.icon && <Icon icon={item.icon} size="sm" />}
      {item.label}
    </MenuItem>
  );
}

/** Commands behind one control. */
export function Menu({ trigger, items = [], groups = [], onAction }: MenuProps) {
  return (
    <MenuTrigger>
      {trigger}
      <Popover className="min-w-[300px] max-w-[calc(100vw-24px)] overflow-auto rounded-[26px] border border-line bg-surface p-2 text-ink shadow-float motion-safe:animate-eclot motion-safe:[animation-timing-function:var(--area-m-ressort-vif)]!">
        <AriaMenu onAction={(key) => onAction(String(key))} className="outline-none">
          {items.map((item) => (
            <Command key={item.id} item={item} />
          ))}
          {groups.map((group) => (
            <MenuSection key={group.id} id={group.id}>
              <Header className="px-[10px] pt-3 pb-1 type-caption font-bold text-ink-2">
                {group.label}
              </Header>
              {group.items.map((item) => (
                <Command key={item.id} item={item} />
              ))}
            </MenuSection>
          ))}
        </AriaMenu>
      </Popover>
    </MenuTrigger>
  );
}
