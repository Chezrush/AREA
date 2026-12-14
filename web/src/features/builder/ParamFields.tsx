import type { Schema } from '@area/api-client';
import { useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Checkbox } from '@/components/Checkbox';
import { Select, type SelectGroup } from '@/components/Select';
import { TextField } from '@/components/TextField';
import type { Params } from '@/features/builder/draft';
import styles from '@/features/builder/ParamFields.module.css';
import { ReferencePicker } from '@/features/builder/ReferencePicker';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { useLocalizedText } from '@/i18n/useLocalizedText';

/** A text that may be longer than this gets a field with several lines. */
const ONE_LINE = 200;

interface ParamFieldsProps {
  schema: Schema<'ParamsSchema'>;
  values: Params;
  /** Data of the earlier steps, which a text can use. */
  references: SelectGroup[];
  errorOf: ErrorOf;
  onChange: (name: string, value: string | boolean) => void;
}

/** One field for each parameter that the catalogue declares, the required ones first. */
export function ParamFields({ schema, values, references, errorOf, onChange }: ParamFieldsProps) {
  const required = schema.required ?? [];
  // The server sorts the properties by name, but keeps the order of the required ones.
  const names = [...new Set([...required, ...Object.keys(schema.properties)])];

  return names.map((name) => {
    const param = schema.properties[name];
    return (
      param && (
        <ParamField
          key={name}
          name={name}
          param={param}
          references={references}
          isRequired={required.includes(name)}
          error={errorOf(name)}
          value={values[name]}
          onChange={(value) => onChange(name, value)}
        />
      )
    );
  });
}

interface ParamFieldProps {
  name: string;
  param: Schema<'ParamSchema'>;
  references: SelectGroup[];
  isRequired: boolean;
  error: string | undefined;
  value: string | boolean | undefined;
  onChange: (value: string | boolean) => void;
}

/** Field of one parameter, chosen from its declared type. The server checks the value. */
function ParamField({
  name,
  param,
  references,
  isRequired,
  error,
  value,
  onChange,
}: ParamFieldProps) {
  const { t } = useTranslation();
  const localized = useLocalizedText();
  const input = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const ownLabel = param.label ? localized(param.label) : name;
  const label = isRequired ? ownLabel : t('builder.param.optional', { label: ownLabel });
  const text = typeof value === 'string' ? value : '';

  function insert(reference: string) {
    const start = input.current?.selectionStart ?? text.length;
    const end = input.current?.selectionEnd ?? start;
    onChange(text.slice(0, start) + reference + text.slice(end));
    // Once the menu is closed and the new text is shown: the user goes on writing after it.
    requestAnimationFrame(() => {
      input.current?.focus();
      input.current?.setSelectionRange(start + reference.length, start + reference.length);
    });
  }

  if (param.type === 'boolean') {
    return (
      <Checkbox isSelected={value === true} onChange={onChange}>
        {ownLabel}
      </Checkbox>
    );
  }
  if (param.enum) {
    return (
      <Select
        label={label}
        error={error}
        placeholder={t('builder.param.placeholder')}
        options={param.enum.map((choice) => ({ id: choice, name: choice }))}
        value={text || null}
        onChange={onChange}
        isRequired={isRequired}
        canBeEmpty={!isRequired}
      />
    );
  }
  const field = (
    <TextField
      label={label}
      error={error}
      value={text}
      onChange={onChange}
      inputRef={input}
      isRequired={isRequired}
      inputMode={inputModeOf(param)}
      isMultiline={param.type === 'string' && (param.maxLength ?? 0) > ONE_LINE}
    />
  );
  // A reference gives text: the server refuses it in a number.
  if (param.type !== 'string' || references.length === 0) return field;
  return (
    <div className={styles.withPicker}>
      {field}
      <div className={styles.picker}>
        <ReferencePicker field={ownLabel} groups={references} onPick={insert} />
      </div>
    </div>
  );
}

/** Keyboard of a phone for a parameter. On iOS, those for numbers have no minus sign. */
function inputModeOf({ type, minimum = -1 }: Schema<'ParamSchema'>) {
  if (type === 'string' || minimum < 0) return 'text';
  return type === 'integer' ? 'numeric' : 'decimal';
}
