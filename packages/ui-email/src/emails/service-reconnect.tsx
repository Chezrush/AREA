import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { list, plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** A service withdrew its access. */
export interface ServiceReconnectProps extends BrandProps {
  service: string;
  account: string;
  /** Names of the AREA that are paused. */
  areas: readonly string[];
  since: string;
  /** What the service answered. */
  reason: string;
  reconnectUrl: string;
  preferencesUrl: string;
}

export default defineMail({
  id: 'serviceReconnect',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      service: 'Twitch',
      account: 'lea_live',
      areas: ['Live Twitch'],
      since: 'Monday 14 December, 20:15',
      reason: 'Authorisation expired',
      reconnectUrl: 'https://area.example/services/twitch',
      preferencesUrl: 'https://area.example/settings/emails',
    } satisfies ServiceReconnectProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      service: 'Twitch',
      account: 'lea_live',
      areas: ['Live Twitch'],
      since: 'Lundi 14 décembre, 20:15',
      reason: 'Autorisation expirée',
      reconnectUrl: 'https://area.example/services/twitch',
      preferencesUrl: 'https://area.example/reglages/e-mails',
    } satisfies ServiceReconnectProps,
  },
  content: (props: ServiceReconnectProps, lang, text) => {
    const { service, since } = props;
    const areas = list(lang, props.areas);
    return {
      subject: fill(text.subject, { service }),
      // French writes the days of the week in lower case inside a sentence.
      preview: fill(text.preview, {
        area: areas,
        since: lang === 'fr' ? since.charAt(0).toLocaleLowerCase(lang) + since.slice(1) : since,
      }),
      tone: 'action',
      icon: 'unplug',
      footer: { kind: 'area', preferencesUrl: props.preferencesUrl },
      body: (
        <>
          <MailTitle>{fill(text.title, { service })}</MailTitle>
          <MailText lead>{rich(text.lead, { service, account: props.account })}</MailText>
          <MailDataBox
            rows={[
              { label: text.paused, value: areas },
              { label: text.since, value: since },
              { label: fill(text.reason, { service }), value: props.reason },
            ]}
          />
          <MailButton href={props.reconnectUrl} icon="plug">
            {fill(text.button, { service })}
          </MailButton>
          <MailText>{fill(plural(lang, props.areas.length, text.after), { areas })}</MailText>
        </>
      ),
    };
  },
});
