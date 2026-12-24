/** Props of {@link Kbd}. */
export interface KbdProps {
  /** The name of the key, such as "Enter" or "J". */
  children: string;
}

/** A key of the keyboard, in a hint about a shortcut. */
export function Kbd({ children }: KbdProps) {
  return (
    <kbd className="inline-flex min-h-[22px] items-center whitespace-nowrap rounded-[6px] border border-edge px-[6px] py-[1px] text-[0.75rem] leading-none font-semibold text-ink-2 [font-family:ui-monospace,monospace]">
      {children}
    </kbd>
  );
}
