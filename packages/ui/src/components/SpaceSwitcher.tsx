import { Check, ChevronsUpDown, Plus } from 'lucide-react';
import {
  Button,
  Header,
  Menu,
  MenuItem,
  MenuSection,
  MenuTrigger,
  Popover,
} from 'react-aria-components';
import { Avatar, type AvatarProps } from './Avatar';
import { Icon } from './Icon';

/** The personal space or a team. */
export interface Space {
  id: string;
  name: string;
  /** Such as the role and the number of AREAs. */
  detail: string;
  /** On the button instead of `detail`, such as "Team · 8 members". */
  summary?: string;
  initials: string;
  color?: NonNullable<AvatarProps['color']>;
  isTeam?: boolean;
}

/** Props of {@link SpaceSwitcher}. */
export interface SpaceSwitcherProps {
  /** Names the control, such as "Change space". */
  label: string;
  /** Written between the label and the name of the space, when read aloud. ":" by default. */
  separator?: string;
  spaces: readonly Space[];
  /** Id of the space shown. */
  current: string;
  onSelect: (id: string) => void;
  personalLabel: string;
  teamsLabel: string;
  createLabel?: string;
  onCreate?: () => void;
  /** A small pill for a top bar, instead of the card of the side bar. */
  isCompact?: boolean;
  /**
   * Follows the SideNav that holds it: the card in the column, the avatar alone on the rail from 768
   * to 1099 px, a pill in the top bar under 768 px.
   */
  isAdaptive?: boolean;
}

const item =
  'flex min-h-[52px] cursor-pointer items-center gap-3 rounded-[18px] px-[10px] py-[6px] outline-none data-focused:bg-s2 data-selected:bg-s2 data-focus-visible:outline-3 data-focus-visible:outline-offset-[-3px] data-focus-visible:outline-ink';

const adaptive = [
  'md:max-[1099px]:justify-center md:max-[1099px]:px-0',
  'max-md:min-h-target max-md:w-auto max-md:rounded-full max-md:py-1 max-md:pr-3 max-md:pl-2',
].join(' ');

function SpaceAvatar({ space }: { space: Space }) {
  return (
    <Avatar
      initials={space.initials}
      color={space.color ?? 'litchi'}
      shape={space.isTeam ? 'team' : 'person'}
      size="sm"
    />
  );
}

/** Says in which space one works, the personal one or a team, and changes it. */
export function SpaceSwitcher({
  label,
  separator = ':',
  spaces,
  current,
  onSelect,
  personalLabel,
  teamsLabel,
  createLabel,
  onCreate,
  isCompact = false,
  isAdaptive = false,
}: SpaceSwitcherProps) {
  const shown = spaces.find((space) => space.id === current) ?? spaces[0];
  const groups = [
    { title: personalLabel, spaces: spaces.filter((space) => !space.isTeam) },
    { title: teamsLabel, spaces: spaces.filter((space) => space.isTeam) },
  ].filter((group) => group.spaces.length > 0);
  if (!shown) return null;
  return (
    <MenuTrigger>
      <Button
        className={`flex min-w-0 cursor-pointer items-center gap-[10px] bg-surface text-left text-ink hover:bg-s2 motion-safe:pressed:scale-[0.97] ${
          isCompact
            ? 'min-h-target rounded-full py-1 pr-3 pl-2'
            : 'min-h-[56px] w-full rounded-[20px] px-[10px] py-2'
        } ${isAdaptive ? adaptive : ''}`}
      >
        <span className="sr-only">
          {label}
          {separator}
        </span>
        <SpaceAvatar space={shown} />
        <span
          className={`flex min-w-0 flex-1 flex-col ${isAdaptive ? 'md:max-[1099px]:sr-only' : ''}`}
        >
          <span
            className={`type-label font-bold [overflow-wrap:anywhere] ${isAdaptive ? 'max-md:truncate' : ''}`}
          >
            {shown.name}
          </span>
          {!isCompact && (
            <span className={`type-caption text-ink-2 ${isAdaptive ? 'max-md:sr-only' : ''}`}>
              {shown.summary ?? shown.detail}
            </span>
          )}
        </span>
        <span className={`flex ${isAdaptive ? 'md:max-[1099px]:hidden' : ''}`}>
          <Icon icon={ChevronsUpDown} size="sm" />
        </span>
      </Button>
      <Popover
        placement="bottom start"
        className="w-[300px] max-w-[calc(100vw-24px)] overflow-auto rounded-[26px] border border-line bg-surface p-2 text-ink shadow-float motion-safe:animate-eclot"
      >
        <Menu
          aria-label={label}
          onAction={(key) => (key === 'create:new' ? onCreate?.() : onSelect(String(key)))}
          className="flex flex-col outline-none"
        >
          {groups.map((group) => (
            <MenuSection key={group.title} selectionMode="single" selectedKeys={[shown.id]}>
              <Header className="px-[10px] pt-[10px] pb-[6px] type-caption font-bold text-ink-2">
                {group.title}
              </Header>
              {group.spaces.map((space) => (
                <MenuItem key={space.id} id={space.id} textValue={space.name} className={item}>
                  {({ isSelected }) => (
                    <>
                      <SpaceAvatar space={space} />
                      <span className="flex min-w-0 flex-1 flex-col">
                        <span className="type-body-strong [overflow-wrap:anywhere]">
                          {space.name}
                        </span>
                        <span className="type-caption text-ink-2">{space.detail}</span>
                      </span>
                      {isSelected && <Icon icon={Check} size="sm" />}
                    </>
                  )}
                </MenuItem>
              ))}
            </MenuSection>
          ))}
          {onCreate && createLabel !== undefined && (
            <MenuItem
              id="create:new"
              textValue={createLabel}
              className={`${item} border-t border-line`}
            >
              <Icon icon={Plus} />
              <span className="type-body-strong">{createLabel}</span>
            </MenuItem>
          )}
        </Menu>
      </Popover>
    </MenuTrigger>
  );
}
