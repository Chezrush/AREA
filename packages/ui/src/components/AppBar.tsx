import { ArrowLeft, Pencil } from 'lucide-react';
import type { ReactNode } from 'react';
import { Input, Label, Link, TextField } from 'react-aria-components';
import { Icon } from './Icon';

const name =
  'font-poster text-[1.75rem] leading-none font-black tracking-[-0.02em] [font-stretch:64%]';

/** Props of {@link AppBar}. */
export type AppBarProps = {
  back: { href: string; label: string };
  /** Above the title, such as "Name of the AREA". */
  overline: string;
  title: string;
  /** State and actions, such as a StatusBadge, a Switch and a Button. */
  children?: ReactNode;
} & {
  /** Makes the title an input. */
  onTitleChange?: (title: string) => void;
};

/** The floating bar at the top of a full screen task, such as the builder. */
export function AppBar({ back, overline, title, onTitleChange, children }: AppBarProps) {
  return (
    <header className="sticky top-4 z-10 mx-4 flex flex-wrap items-center gap-x-5 gap-y-2 rounded-[26px] border border-glass-edge bg-glass-bg py-[10px] pr-[14px] pl-[10px] text-ink shadow-float backdrop-blur-bar dark:[--switch-on:var(--area-s2)] [@media(prefers-reduced-transparency:reduce)]:bg-glass-opaque">
      <Link
        href={back.href}
        aria-label={back.label}
        className="inline-flex size-target shrink-0 items-center justify-center rounded-full hover:bg-s2 motion-safe:pressed:scale-95"
      >
        <Icon icon={ArrowLeft} />
      </Link>
      <div className="flex min-w-0 flex-[1_1_260px] flex-col">
        {onTitleChange ? (
          <TextField value={title} onChange={onTitleChange} className="flex min-w-0 flex-col">
            <Label className="type-caption text-ink-2">{overline}</Label>
            <span className="flex min-w-0 items-center gap-2">
              <Input
                className={`${name} max-w-full min-w-[120px] rounded-chip bg-transparent text-ellipsis [field-sizing:content]`}
              />
              <span className="flex text-ink-2">
                <Icon icon={Pencil} size="sm" />
              </span>
            </span>
          </TextField>
        ) : (
          <>
            <p className="type-caption text-ink-2">{overline}</p>
            <p className={`${name} truncate`}>{title}</p>
          </>
        )}
      </div>
      {children}
    </header>
  );
}
