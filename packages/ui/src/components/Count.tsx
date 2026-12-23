/** The number next to a label in navigation controls. Not part of the public API. */
export function Count({ value }: { value: number }) {
  return <span className="rounded-full bg-ink px-2 type-caption text-ground">{value}</span>;
}
