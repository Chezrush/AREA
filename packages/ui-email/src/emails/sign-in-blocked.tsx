import { MailButton, MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** Too many wrong passwords. */
export interface SignInBlockedProps extends BrandProps {
  attempts: number;
  minutes: number;
  lastAttempt: string;
  ip: string;
  place: string;
  unblockedAt: string;
  resetUrl: string;
}

export default defineMail({
  id: 'signInBlocked',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      attempts: 5,
      minutes: 15,
      lastAttempt: 'Monday 21 December, 09:38',
      ip: '192.0.2.4',
      place: 'Frankfurt, Germany',
      unblockedAt: '09:53',
      resetUrl: 'https://area.example/password',
    } satisfies SignInBlockedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      attempts: 5,
      minutes: 15,
      lastAttempt: 'Lundi 21 décembre, 09:38',
      ip: '192.0.2.4',
      place: 'Francfort, Allemagne',
      unblockedAt: '09:53',
      resetUrl: 'https://area.example/mot-de-passe',
    } satisfies SignInBlockedProps,
  },
  content: (props: SignInBlockedProps, lang, text) => ({
    subject: fill(text.subject, { attempts: amount(lang, 'attempts', props.attempts) }),
    preview: fill(text.preview, { duration: amount(lang, 'minutes', props.minutes) }),
    tone: 'alert',
    icon: 'lock',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>
          {fill(text.lead, {
            attempts: amount(lang, 'wrongPasswords', props.attempts),
            duration: amount(lang, 'minutes', props.minutes),
          })}
        </MailText>
        <MailDataBox
          rows={[
            { label: text.lastAttempt, value: props.lastAttempt },
            { label: locales[lang].common.ip, value: props.ip },
            {
              label: locales[lang].common.place,
              value: fill(locales[lang].common.approximate, { place: props.place }),
            },
            { label: text.unblocked, value: props.unblockedAt },
          ]}
        />
        <MailText>{fill(text.wait, { duration: amount(lang, 'minutes', props.minutes) })}</MailText>
        <MailButton href={props.resetUrl} icon="key" variant="ghost">
          {text.button}
        </MailButton>
        <MailNote icon="shieldAlert">{rich(text.note)}</MailNote>
      </>
    ),
  }),
});
