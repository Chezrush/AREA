import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { type Tone, tones } from './tones';

/** One thing that happened. */
export interface TimelineEvent {
  id: string;
  /** When, such as "09:30" or "12 Dec". */
  time: string;
  title: ReactNode;
  text?: ReactNode;
  /** Who or what did it, under the time. */
  author?: string;
  /** In the dot of the thread. */
  icon?: LucideIcon;
  tone?: Tone;
}

/** The events of one day, or all events when the days do not matter. */
export interface TimelineDay {
  id: string;
  label?: string;
  events: readonly TimelineEvent[];
}

/** Props of {@link Timeline}. */
export interface TimelineProps {
  days: readonly TimelineDay[];
  /** "thread" links the events with dots. "log" is a plain table of changes, the time first. */
  variant?: 'thread' | 'log';
}

/** What happened, from the newest to the oldest. */
export function Timeline({ days, variant = 'thread' }: TimelineProps) {
  return (
    <ol className="flex flex-col gap-[18px] text-ink">
      {days.map((day) => (
        <li key={day.id} className="flex flex-col gap-2">
          {day.label !== undefined && (
            <p className="type-caption font-bold text-ink-2">{day.label}</p>
          )}
          <ol className="flex flex-col">
            {day.events.map((event) =>
              variant === 'log' ? (
                <li
                  key={event.id}
                  className="flex min-h-[52px] items-center gap-3 border-t border-line py-2 first:border-t-0"
                >
                  <span className="w-[96px] shrink-0 type-label text-ink-2">{event.time}</span>
                  <span className="min-w-0 flex-1">
                    <span className="block">{event.title}</span>
                    {event.text !== undefined && (
                      <span className="block type-label text-ink-2">{event.text}</span>
                    )}
                  </span>
                  {event.author !== undefined && (
                    <span className="type-caption text-ink-2">{event.author}</span>
                  )}
                </li>
              ) : (
                <li
                  key={event.id}
                  // The line from the dot above, behind no text.
                  className="relative flex items-start gap-[14px] py-[10px] [&+li]:before:absolute [&+li]:before:-top-[10px] [&+li]:before:left-[15px] [&+li]:before:h-[20px] [&+li]:before:w-[2px] [&+li]:before:bg-line"
                >
                  <span
                    aria-hidden="true"
                    className={`${tones[event.tone ?? 'off']} flex size-[32px] shrink-0 items-center justify-center rounded-full bg-(--tone) text-(--tone-ink)`}
                  >
                    {event.icon && <Icon icon={event.icon} size="sm" />}
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block type-body-strong">{event.title}</span>
                    {event.text !== undefined && (
                      <span className="block type-label text-ink-2">{event.text}</span>
                    )}
                  </span>
                  <span className="text-right type-caption whitespace-nowrap text-ink-2">
                    {event.time}
                    {event.author !== undefined && <span className="block">{event.author}</span>}
                  </span>
                </li>
              ),
            )}
          </ol>
        </li>
      ))}
    </ol>
  );
}
