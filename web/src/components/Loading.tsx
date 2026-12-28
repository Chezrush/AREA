import { Text } from '@area/ui';

/** Says that something is loading, to screen readers too. */
export function Loading({ children }: { children: string }) {
  return (
    <div role="status">
      <Text tone="muted">{children}</Text>
    </div>
  );
}
