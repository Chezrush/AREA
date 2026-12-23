import { tv, type VariantProps } from 'tailwind-variants';

const block = tv({
  base: 'block w-full animate-pulse bg-s2 motion-reduce:animate-none',
  variants: {
    height: {
      text: 'h-4 rounded-chip',
      row: 'h-7 rounded-field',
      card: 'h-9 rounded-card',
    },
  },
});

/** Props of {@link Skeleton}. */
export type SkeletonProps = VariantProps<typeof block> & {
  /** Number of blocks. */
  rows?: number;
};

/**
 * The shape of content that is loading. It is hidden from assistive technologies: put `aria-busy`
 * on the region it stands in.
 */
export function Skeleton({ rows = 1, height = 'text' }: SkeletonProps) {
  return (
    <span aria-hidden="true" className="flex w-full flex-col gap-2">
      {Array.from({ length: rows }, (_, row) => (
        // The blocks are identical and never reordered.
        // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
        <span key={row} className={block({ height })} />
      ))}
    </span>
  );
}
