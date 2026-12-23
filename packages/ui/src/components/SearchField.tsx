import { Search, X } from 'lucide-react';
import {
  SearchField as AriaSearchField,
  type SearchFieldProps as AriaSearchFieldProps,
  Button,
  Input,
  Label,
} from 'react-aria-components';
import { fieldBox, fieldInput } from './field';
import { Icon } from './Icon';

/** Props of {@link SearchField}. */
export type SearchFieldProps = Pick<
  AriaSearchFieldProps,
  'value' | 'defaultValue' | 'onChange' | 'onSubmit' | 'isDisabled'
> & {
  /** Names the field. It is not shown. */
  label: string;
  /** Name of the button that empties the field. */
  clearLabel: string;
  placeholder?: string;
};

/** A search box with a button that empties it. */
export function SearchField({ label, clearLabel, placeholder, ...props }: SearchFieldProps) {
  return (
    <AriaSearchField {...props} className="group flex min-w-0 flex-col">
      <Label className="sr-only">{label}</Label>
      <div className={fieldBox}>
        <Icon icon={Search} />
        <Input
          {...(placeholder !== undefined && { placeholder })}
          className={`${fieldInput} [&::-webkit-search-cancel-button]:appearance-none`}
        />
        <Button
          aria-label={clearLabel}
          className="-mr-3 inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full pressed:scale-95 group-empty:hidden"
        >
          <Icon icon={X} size="sm" />
        </Button>
      </div>
    </AriaSearchField>
  );
}
