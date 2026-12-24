import { type LucideIcon, Search, X } from 'lucide-react';
import type { ReactNode } from 'react';
import {
  Button as AriaButton,
  Autocomplete,
  Dialog,
  Header,
  Input,
  Menu,
  MenuItem,
  MenuSection,
  Modal,
  ModalOverlay,
  SearchField,
  Text,
} from 'react-aria-components';
import { scrim } from './Dialog';
import { Icon } from './Icon';
import { Kbd } from './Kbd';

/** One result of the {@link CommandPalette}. */
export interface Command {
  id: string;
  title: string;
  detail?: string;
  icon: LucideIcon;
  /** Where it leads: the result is then a link, which Cmd or Ctrl with Enter opens in a new tab. */
  href?: string;
  /** Keys that do the same, such as ["G", "U"]. */
  keys?: readonly string[];
}

/** Results of one kind. */
export interface CommandGroup {
  label: string;
  commands: readonly Command[];
}

/** Props of {@link CommandPalette}. */
export interface CommandPaletteProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  /** Names the dialog and the search field. */
  label: string;
  query: string;
  onQueryChange: (query: string) => void;
  /** Already filtered for the query by the caller. */
  groups: readonly CommandGroup[];
  onSelect: (id: string) => void;
  emptyLabel: string;
  /** Under the empty label, what the search covers. */
  emptyDetail?: string;
  /** The key that closes the palette, such as "Esc". */
  closeKey: string;
  /** Names the button that closes the palette on a small screen, such as "Close". */
  closeLabel: string;
  /** Keyboard hints, written with Kbd. */
  footer?: ReactNode;
}

/** Search for anything of the back-office and go to it, with the keyboard alone. */
export function CommandPalette({
  isOpen,
  onOpenChange,
  label,
  query,
  onQueryChange,
  groups,
  onSelect,
  emptyLabel,
  emptyDetail,
  closeKey,
  closeLabel,
  footer,
}: CommandPaletteProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      isDismissable
      className={`${scrim} items-start justify-center px-[20px] pt-[96px] pb-[20px] max-sm:px-3 max-sm:pt-3`}
    >
      <Modal className="flex max-h-full w-full max-w-[680px] flex-col overflow-hidden rounded-[32px] bg-s1 text-ink shadow-float motion-safe:animate-eclot">
        <Dialog aria-label={label} className="flex min-h-0 flex-col outline-none">
          {/* The search field would first clear itself on Escape: here it closes at once. */}
          <div
            className="contents"
            onKeyDownCapture={(event) => {
              if (event.key !== 'Escape') return;
              event.preventDefault();
              event.stopPropagation();
              onOpenChange(false);
            }}
          >
            <Autocomplete inputValue={query} onInputChange={onQueryChange}>
              <div className="flex items-center border-b border-line">
                <SearchField
                  aria-label={label}
                  autoFocus
                  className="flex min-w-0 flex-1 items-center gap-3 px-[20px] py-4 has-[input:focus-visible]:outline-2 has-[input:focus-visible]:-outline-offset-2 has-[input:focus-visible]:outline-ink"
                >
                  <Icon icon={Search} />
                  <Input className="min-h-target min-w-0 flex-1 bg-transparent text-[1.25rem] leading-[1.2] font-semibold outline-none focus-visible:outline-none [&::-webkit-search-cancel-button]:hidden" />
                  <span aria-hidden="true" className="max-sm:hidden">
                    <Kbd>{closeKey}</Kbd>
                  </span>
                </SearchField>
                <AriaButton
                  aria-label={closeLabel}
                  onPress={() => onOpenChange(false)}
                  className="mr-2 inline-flex size-11 shrink-0 cursor-pointer items-center justify-center rounded-full outline-none focus-visible:outline-2 focus-visible:outline-ink sm:hidden"
                >
                  <Icon icon={X} />
                </AriaButton>
              </div>
              <Menu
                aria-label={label}
                onAction={(key) => onSelect(String(key))}
                renderEmptyState={() => (
                  <div className="flex flex-col gap-1 p-3">
                    <p className="type-body-strong">{emptyLabel}</p>
                    {emptyDetail !== undefined && (
                      <p className="type-label text-ink-2">{emptyDetail}</p>
                    )}
                  </div>
                )}
                className="max-h-[520px] min-h-0 overflow-auto p-2"
              >
                {groups.map((group) => (
                  <MenuSection key={group.label}>
                    <Header className="px-3 pt-3 pb-[6px] font-web text-[0.75rem] leading-none font-bold tracking-[0.06em] text-ink-2 uppercase">
                      {group.label}
                    </Header>
                    {group.commands.map((command) => (
                      <MenuItem
                        key={command.id}
                        id={command.id}
                        textValue={command.title}
                        {...(command.href !== undefined && { href: command.href })}
                        className="flex min-h-[52px] cursor-pointer items-center gap-3 rounded-[16px] border-2 border-transparent px-[10px] py-1 outline-none transition-transform hover:bg-s2 data-focused:border-ink data-focused:bg-s2 motion-safe:data-focused:translate-x-1"
                      >
                        <span className="flex text-ink-2">
                          <Icon icon={command.icon} size="sm" />
                        </span>
                        <span className="flex min-w-0 flex-1 flex-col">
                          <Text slot="label" className="type-body-strong">
                            {command.title}
                          </Text>
                          {command.detail !== undefined && (
                            <Text slot="description" className="type-label text-ink-2">
                              {command.detail}
                            </Text>
                          )}
                        </span>
                        {command.keys !== undefined && (
                          <span aria-hidden="true" className="flex gap-2 max-sm:hidden">
                            {command.keys.map((key) => (
                              <Kbd key={key}>{key}</Kbd>
                            ))}
                          </span>
                        )}
                      </MenuItem>
                    ))}
                  </MenuSection>
                ))}
              </Menu>
            </Autocomplete>
            {footer !== undefined && (
              <div className="flex flex-wrap items-center gap-x-4 gap-y-[6px] border-t border-line px-[20px] py-3 text-[0.8125rem] font-medium text-ink-2 max-sm:hidden">
                {footer}
              </div>
            )}
          </div>
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
