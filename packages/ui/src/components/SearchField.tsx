import { Search, X } from 'lucide-react';
import {
  SearchField as AriaSearchField,
  type SearchFieldProps as AriaSearchFieldProps,
  Button,
  Input,
  Label,
} from 'react-aria-components';
import { FieldLabel, fieldBox, fieldInput, fieldRoot } from './field';
import { Icon } from './Icon';
import { Kbd } from './Kbd';

/** Props of {@link SearchField}. */
export type SearchFieldProps = Pick<
  AriaSearchFieldProps,
  'value' | 'defaultValue' | 'onChange' | 'onSubmit' | 'isDisabled'
> & {
  /** Names the field. It is shown only with `isLabelVisible`. */
  label: string;
  /** Writes the label above the box, as next to filters. */
  isLabelVisible?: boolean;
  /** Name of the button that empties the field. */
  clearLabel: string;
  placeholder?: string;
  /**
   * The key that focuses the field, such as "/", written in the empty box. The page listens to
   * the key itself.
   */
  shortcut?: string;
};

/** A search box with a button that empties it. */
export function SearchField({
  label,
  isLabelVisible = false,
  clearLabel,
  placeholder,
  shortcut,
  ...props
}: SearchFieldProps) {
  return (
    <AriaSearchField {...props} className={`group ${fieldRoot}`}>
      {isLabelVisible ? <FieldLabel label={label} /> : <Label className="sr-only">{label}</Label>}
      <div className={fieldBox}>
        <Icon icon={Search} />
        <Input
          {...(placeholder !== undefined && { placeholder })}
          {...(shortcut !== undefined && { 'aria-keyshortcuts': shortcut })}
          className={`${fieldInput} [&::-webkit-search-cancel-button]:appearance-none`}
        />
        {shortcut !== undefined && (
          <span aria-hidden="true" className="hidden group-empty:flex">
            <Kbd>{shortcut}</Kbd>
          </span>
        )}
        <Button
          aria-label={clearLabel}
          className="-mr-3 inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full motion-safe:pressed:scale-95 group-empty:hidden"
        >
          <Icon icon={X} size="sm" />
        </Button>
      </div>
    </AriaSearchField>
  );
}
