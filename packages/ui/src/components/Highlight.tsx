/** Props of {@link Highlight}. */
export interface HighlightProps {
  text: string;
  /** What was searched: every occurrence is marked, whatever its case. */
  query: string;
}

/** A text with what the search found in it marked. */
export function Highlight({ text, query }: HighlightProps) {
  const needle = query.trim();
  if (needle === '') return text;
  const escaped = needle.replaceAll(/[.*+?^${}()|[\]\\]/g, '\\$&');
  // With a capture group, the matches are the odd parts.
  return text.split(new RegExp(`(${escaped})`, 'gi')).map((part, index) =>
    index % 2 === 1 ? (
      // biome-ignore lint/suspicious/noArrayIndexKey: the parts of one text never move.
      <mark key={`${index}-${part}`} className="rounded-[4px] bg-pistache px-[2px] text-cassis">
        {part}
      </mark>
    ) : (
      part
    ),
  );
}
