/** Props of {@link Code}. */
export interface CodeProps {
  /** An identifier read letter by letter, such as a version, a pod name or a reference. */
  children: string;
}

/** A technical identifier, in the typeface of code. */
export function Code({ children }: CodeProps) {
  return (
    <code className="text-[0.8125rem] font-semibold [font-family:ui-monospace,monospace] [overflow-wrap:anywhere]">
      {children}
    </code>
  );
}
