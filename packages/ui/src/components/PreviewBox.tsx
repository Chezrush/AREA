import { ExternalLink, type LucideIcon } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Icon } from './Icon';

/** Props of {@link PreviewBox}. */
export interface PreviewBoxProps {
  /** Says who will see this, such as "What Léa will see". */
  label: string;
  /** Before the text, such as the icon the reader will see with it. */
  icon?: LucideIcon;
  children: ReactNode;
}

/** What someone else will read, shown before it is sent. */
export function PreviewBox({ label, icon, children }: PreviewBoxProps) {
  const id = useId();
  return (
    <figure aria-labelledby={id} className="rounded-[20px] bg-s2 px-4 py-[14px] text-ink">
      <figcaption id={id} className="mb-[6px] type-caption font-bold text-ink-2">
        {label}
      </figcaption>
      <div className="flex items-start gap-2 type-body-strong [overflow-wrap:anywhere]">
        {icon && (
          <span className="flex pt-[3px]">
            <Icon icon={icon} size="sm" />
          </span>
        )}
        <div className="min-w-0">{children}</div>
      </div>
    </figure>
  );
}

/** Props of {@link SidebarItemPreview}. */
export interface SidebarItemPreviewProps {
  /** Names the preview, such as "In the sidebar". */
  label: string;
  icon: LucideIcon;
  itemLabel: string;
  /** Under the preview, such as "Opens in a new tab.". */
  note?: string;
}

/** A link of the navigation as it will look, while it is being written. It cannot be followed. */
export function SidebarItemPreview({ label, icon, itemLabel, note }: SidebarItemPreviewProps) {
  const id = useId();
  return (
    <figure aria-labelledby={id} className="flex min-w-0 flex-col gap-[10px] text-ink">
      <figcaption id={id} className="type-caption font-bold text-ink-2">
        {label}
      </figcaption>
      <div className="rounded-[20px] bg-ground p-[10px]">
        <p className="flex min-h-[50px] items-center gap-3 px-[18px] font-web text-[1rem] leading-[1.35] font-semibold text-ink-2">
          <Icon icon={icon} size="sm" />
          <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">{itemLabel}</span>
          <Icon icon={ExternalLink} size="sm" />
        </p>
      </div>
      {note !== undefined && <p className="type-caption text-ink-2">{note}</p>}
    </figure>
  );
}
