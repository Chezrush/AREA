import { ChevronLeft, ChevronRight } from 'lucide-react';
import { type ReactNode, useEffect, useRef } from 'react';
import { ToolButton } from './ToolButton';

/** Props of {@link Pagination}. */
export interface PaginationProps {
  /** What is shown, such as "1–10 of 18 240". */
  summary: string;
  /** Keyboard shortcuts of the list, written with Kbd. */
  hints?: ReactNode;
  previousLabel: string;
  nextLabel: string;
  /** Absent on the first page. */
  onPrevious?: () => void;
  /** Absent on the last page. */
  onNext?: () => void;
}

/** The foot of a long list: where the reader is, and the pages around. */
export function Pagination({
  summary,
  hints,
  previousLabel,
  nextLabel,
  onPrevious,
  onNext,
}: PaginationProps) {
  const buttons = useRef<HTMLDivElement>(null);
  const pressed = useRef<0 | 1 | null>(null);
  const hasPrevious = onPrevious !== undefined;
  const hasNext = onNext !== undefined;

  // The pressed button is disabled on the last page: the focus must not be lost with it.
  // biome-ignore lint/correctness/useExhaustiveDependencies: they say when a button got disabled.
  useEffect(() => {
    const [previous, next] = buttons.current?.querySelectorAll('button') ?? [];
    if (pressed.current === null || !previous || !next) return;
    const [own, other] = pressed.current === 0 ? [previous, next] : [next, previous];
    const target = [own, other].find((button) => !button.disabled);
    const focused = document.activeElement;
    const isLost =
      focused === document.body || (focused instanceof HTMLButtonElement && focused.disabled);
    if (target && isLost) target.focus();
  }, [hasPrevious, hasNext]);

  return (
    <div className="flex flex-wrap items-center justify-between gap-[10px] px-3 pt-[10px] pb-[2px] font-web text-[0.8125rem] leading-[1.3] font-medium text-ink-2">
      <p role="status">{summary}</p>
      {hints !== undefined && <p className="inline-flex flex-wrap items-center gap-2">{hints}</p>}
      <div ref={buttons} className="inline-flex gap-1">
        <ToolButton
          icon={ChevronLeft}
          aria-label={previousLabel}
          isDisabled={onPrevious === undefined}
          {...(onPrevious && {
            onPress: () => {
              pressed.current = 0;
              onPrevious();
            },
          })}
        />
        <ToolButton
          icon={ChevronRight}
          aria-label={nextLabel}
          isDisabled={onNext === undefined}
          {...(onNext && {
            onPress: () => {
              pressed.current = 1;
              onNext();
            },
          })}
        />
      </div>
    </div>
  );
}
