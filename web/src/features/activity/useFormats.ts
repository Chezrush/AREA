import { useTranslation } from 'react-i18next';

/** Gives how the page writes days, rates and durations, in the language of the interface. */
export function useFormats() {
  const { i18n } = useTranslation();
  const language = i18n.language;
  // The server counts UTC days: the local time zone must not move them to the day before.
  const date = new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeZone: 'UTC' });
  const percent = new Intl.NumberFormat(language, { style: 'percent', maximumFractionDigits: 1 });
  const unit = (value: number, name: 'hour' | 'minute' | 'second') =>
    new Intl.NumberFormat(language, {
      style: 'unit',
      unit: name,
      maximumFractionDigits: 1,
    }).format(value);

  return {
    day: (value: string) => date.format(new Date(value)),
    rate: (value: number) => percent.format(value),
    duration: (seconds: number) => {
      if (seconds < 60) return unit(seconds, 'second');
      const total = Math.round(seconds);
      const hours = Math.floor(total / 3600);
      const minutes = Math.floor((total % 3600) / 60);
      return [
        hours > 0 && unit(hours, 'hour'),
        minutes > 0 && unit(minutes, 'minute'),
        total % 60 > 0 && unit(total % 60, 'second'),
      ]
        .filter(Boolean)
        .join(' ');
    },
  };
}
