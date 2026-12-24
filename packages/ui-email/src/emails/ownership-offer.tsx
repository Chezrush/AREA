import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** The ownership of a team is offered to a member. */
export interface OwnershipOfferProps extends BrandProps {
  owner: string;
  team: string;
  validDays: number;
  validUntil: string;
  acceptUrl: string;
  declineUrl: string;
}

export default defineMail({
  id: 'ownershipOffer',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      owner: 'Léa Martin',
      team: 'Studio Léa',
      validDays: 7,
      validUntil: '28 December',
      acceptUrl: 'https://area.example/ownership/accept',
      declineUrl: 'https://area.example/ownership/decline',
    } satisfies OwnershipOfferProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      owner: 'Léa Martin',
      team: 'Studio Léa',
      validDays: 7,
      validUntil: '28 décembre',
      acceptUrl: 'https://area.example/propriete/accepter',
      declineUrl: 'https://area.example/propriete/refuser',
    } satisfies OwnershipOfferProps,
  },
  content: (props: OwnershipOfferProps, lang, text) => {
    const { owner, team, validDays: days } = props;
    return {
      subject: fill(text.subject, { owner, team }),
      preview: fill(text.preview, { duration: amount(lang, 'days', days) }),
      tone: 'action',
      icon: 'crown',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { owner, team })}</MailText>
          <MailList
            items={[
              { icon: 'crown', text: text.power },
              { icon: 'receipt', text: text.billing },
            ]}
          />
          <MailButton href={props.acceptUrl} icon="crown">
            {text.accept}
          </MailButton>
          <MailButton href={props.declineUrl} variant="ghost">
            {text.decline}
          </MailButton>
          <MailText>
            {fill(text.validity, { duration: amount(lang, 'days', days), date: props.validUntil })}
          </MailText>
        </>
      ),
    };
  },
});
