/** Props of {@link ScreenshotThumb}. */
export interface ScreenshotThumbProps {
  /** Describes the capture, such as "Screenshot of Malik Diallo". */
  label: string;
  /** The picture. Without it, a sketch of a phone screen holds its place. */
  src?: string;
}

/** A phone capture in small, such as in a list of feedback. */
export function ScreenshotThumb({ label, src }: ScreenshotThumbProps) {
  const frame =
    'inline-flex h-[92px] w-[60px] shrink-0 flex-col gap-[5px] overflow-hidden rounded-[12px] bg-s2 shadow-[inset_0_0_0_2px_var(--area-edge)]';
  if (src !== undefined) {
    return (
      <span className={frame}>
        <img src={src} alt={label} className="size-full object-cover" />
      </span>
    );
  }
  return (
    <span role="img" aria-label={label} className={`${frame} p-[7px]`}>
      <span className="h-[22px] w-full rounded-[6px] bg-mandarine" />
      <span className="h-[14px] w-[70%] rounded-[5px] bg-pistache" />
      <span className="h-2 w-[85%] rounded-[4px] bg-line" />
      <span className="h-2 w-[60%] rounded-[4px] bg-line" />
    </span>
  );
}
