/** The number to act on, next to a link of the navigation. Not part of the public API. */
export function Count({ value }: { value: number }) {
  return (
    <span className="inline-block min-w-[24px] rounded-full bg-grenadine px-2 py-[2px] text-center type-caption font-semibold tabular-nums text-cassis motion-safe:animate-coche">
      {value}
    </span>
  );
}
