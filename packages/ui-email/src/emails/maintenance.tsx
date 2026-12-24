import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { sentenceStart } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** A planned maintenance. */
export interface MaintenanceProps extends BrandProps {
  day: string;
  start: string;
  end: string;
  timeZone: string;
  minutes: number;
  statusUrl: string;
}

export default defineMail({
  id: 'maintenance',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      day: 'Sunday 27 December',
      start: '6:00',
      end: '6:30',
      timeZone: 'Paris time',
      minutes: 30,
      statusUrl: 'https://status.area.example',
    } satisfies MaintenanceProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      day: 'dimanche 27 décembre',
      start: '6:00',
      end: '6:30',
      timeZone: 'heure de Paris',
      minutes: 30,
      statusUrl: 'https://status.area.example',
    } satisfies MaintenanceProps,
  },
  content: (props: MaintenanceProps, lang, text) => {
    const { day, start, end } = props;
    return {
      subject: fill(text.subject, { day, start, end }),
      preview: fill(text.preview, { end }),
      tone: 'info',
      icon: 'wrench',
      footer: { kind: 'service', statusUrl: props.statusUrl },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>
            {fill(text.lead, {
              day: sentenceStart(lang, day),
              start,
              end,
              zone: props.timeZone,
            })}
          </MailText>
          <MailList
            items={[
              { icon: 'clock', text: fill(text.queued, { end }) },
              { icon: 'phone', text: text.message },
              {
                icon: 'timer',
                text: fill(text.length, { duration: amount(lang, 'minutes', props.minutes) }),
              },
            ]}
          />
          <MailButton href={props.statusUrl} icon="activity" variant="ghost">
            {text.button}
          </MailButton>
        </>
      ),
    };
  },
});
