import { ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';
import {
  Disclosure as AriaDisclosure,
  Button,
  DisclosurePanel,
  Heading,
} from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Disclosure}. */
export interface DisclosureProps {
  /** What is hidden, such as "Technical details". */
  title: ReactNode;
  /** Level of the title in the page, 3 by default. */
  level?: 2 | 3 | 4;
  /** Told when it opens or closes, such as to load the content only then. */
  onExpandedChange?: (isExpanded: boolean) => void;
  children: ReactNode;
  defaultExpanded?: boolean;
}

/** A part the reader opens when they need it, such as the raw error of a failed step. */
export function Disclosure({
  title,
  level = 3,
  children,
  defaultExpanded = false,
  onExpandedChange,
}: DisclosureProps) {
  return (
    <AriaDisclosure
      defaultExpanded={defaultExpanded}
      {...(onExpandedChange && { onExpandedChange })}
      className="group min-w-0 rounded-[18px] bg-s2 px-4 text-ink"
    >
      <Heading level={level}>
        <Button
          slot="trigger"
          className="flex min-h-[52px] w-full cursor-pointer items-center gap-2 rounded-field text-left type-body-strong"
        >
          <span className="flex transition-transform duration-press group-expanded:rotate-90">
            <Icon icon={ChevronRight} size="sm" />
          </span>
          {title}
        </Button>
      </Heading>
      <DisclosurePanel>
        <div className="min-w-0 pb-4 type-label [overflow-wrap:anywhere]">{children}</div>
      </DisclosurePanel>
    </AriaDisclosure>
  );
}
