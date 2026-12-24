/** The word beside the logo of the back-office. Not part of the public API. */
export function BrandTag({ label }: { label: string }) {
  return (
    <span className="rounded-[8px] bg-ink px-2 py-[6px] font-web text-[0.75rem] leading-none font-extrabold tracking-[0.08em] text-ground uppercase">
      {label}
    </span>
  );
}
