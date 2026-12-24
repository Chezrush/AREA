import { tv, type VariantProps } from 'tailwind-variants';

// A light crosses the block; without motion it stays outside of it.
const block = tv({
  base: [
    'relative block overflow-hidden bg-s2',
    'after:absolute after:inset-0 after:[transform:translateX(-100%)] after:bg-linear-to-r',
    'after:from-transparent after:via-surface after:to-transparent after:opacity-60',
    'motion-safe:after:animate-shimmer',
  ],
  variants: {
    height: {
      text: 'h-4 w-full rounded-chip',
      row: 'h-7 w-full rounded-field',
      card: 'h-9 w-full rounded-[34px]',
      // The featured banner of the Store, and one card of its grid.
      banner: 'h-[360px] w-full rounded-[52px]',
      tile: 'h-[330px] w-full rounded-[38px]',
    },
  },
});

/** A line of a list still loading: a drop, two lines of text and a pill. */
function Item({ width }: { width: string }) {
  return (
    <span className="flex items-center gap-[18px] rounded-[34px] bg-surface px-[26px] py-[22px]">
      <span className={block({ className: 'size-[52px] shrink-0 rounded-full' })} />
      <span className="flex flex-1 flex-col gap-[10px]">
        <span className={block({ className: `h-4 rounded-chip ${width}` })} />
        <span className={block({ className: 'h-3 w-1/4 rounded-chip' })} />
      </span>
      <span className={block({ className: 'h-[28px] w-[110px] rounded-full max-sm:hidden' })} />
    </span>
  );
}

// Lines of the same length would read as a table.
const widths = ['w-[46%]', 'w-[62%]', 'w-[38%]', 'w-[55%]', 'w-[48%]'];

/** Props of {@link Skeleton}. */
export type SkeletonProps = {
  /** `item` is a whole line of a list, on its own surface. */
  height?: VariantProps<typeof block>['height'] | 'item';
  /** Number of blocks. */
  rows?: number;
};

/**
 * The shape of content that is loading. It is hidden from assistive technologies: put `aria-busy`
 * on the region it stands in.
 */
export function Skeleton({ rows = 1, height = 'text' }: SkeletonProps) {
  return (
    <span
      aria-hidden="true"
      className={`flex w-full flex-col ${height === 'item' ? 'gap-3' : 'gap-2'}`}
    >
      {Array.from({ length: rows }, (_, row) =>
        height === 'item' ? (
          // The blocks are never reordered.
          // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
          <Item key={row} width={widths[row % widths.length] ?? 'w-1/2'} />
        ) : (
          // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
          <span key={row} className={block({ height })} />
        ),
      )}
    </span>
  );
}
