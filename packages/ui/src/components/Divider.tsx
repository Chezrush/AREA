import { Separator } from 'react-aria-components';

/** Props of {@link Divider}. */
export interface DividerProps {
  orientation?: 'horizontal' | 'vertical';
}

/** A line between two groups, exposed as a separator. */
export function Divider({ orientation = 'horizontal' }: DividerProps) {
  return (
    <Separator
      orientation={orientation}
      className={
        orientation === 'horizontal'
          ? 'w-full border-t border-line'
          : 'self-stretch border-l border-line'
      }
    />
  );
}
