import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { Checkbox } from '@/components/Checkbox';
import { Select } from '@/components/Select';
import { TextField } from '@/components/TextField';
import type { Params } from '@/features/builder/draft';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { useLocalizedText } from '@/i18n/useLocalizedText';

/** A text that may be longer than this gets a field with several lines. */
const ONE_LINE = 200;

interface ParamFieldsProps {
  schema: Schema<'ParamsSchema'>;
  values: Params;
  errorOf: ErrorOf;
  onChange: (name: string, value: string | boolean) => void;
}

/** One field for each parameter that the catalogue declares, the required ones first. */
export function ParamFields({ schema, values, errorOf, onChange }: ParamFieldsProps) {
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
  isRequired: boolean;
  error: string | undefined;
  value: string | boolean | undefined;
  onChange: (value: string | boolean) => void;
}

/** Field of one parameter, chosen from its declared type. The server checks the value. */
function ParamField({ name, param, isRequired, error, value, onChange }: ParamFieldProps) {
  const { t } = useTranslation();
  const localized = useLocalizedText();
  const ownLabel = param.label ? localized(param.label) : name;
  const label = isRequired ? ownLabel : t('builder.param.optional', { label: ownLabel });
  const text = typeof value === 'string' ? value : '';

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
  return (
    <TextField
      label={label}
      error={error}
      value={text}
      onChange={onChange}
      isRequired={isRequired}
      inputMode={inputModeOf(param)}
      isMultiline={param.type === 'string' && (param.maxLength ?? 0) > ONE_LINE}
    />
  );
}

/** Keyboard of a phone for a parameter. On iOS, those for numbers have no minus sign. */
function inputModeOf({ type, minimum = -1 }: Schema<'ParamSchema'>) {
  if (type === 'string' || minimum < 0) return 'text';
  return type === 'integer' ? 'numeric' : 'decimal';
}
