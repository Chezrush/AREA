import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** A back-office action needs a second person. */
export interface BackofficeApprovalProps extends BrandProps {
  requester: string;
  /** Short form of the action, for the subject. */
  summary: string;
  action: string;
  reason: string;
  ticket: string;
  requestedAt: string;
  expiresHours: number;
  approvalUrl: string;
}

export default defineMail({
  id: 'backofficeApproval',
  sender: 'backoffice',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      requester: 'Camille Roux',
      summary: 'delete the account of Léa Martin',
      action: 'Delete the account of Léa Martin, her 4 AREA and her history',
      reason: 'GDPR deletion request, ticket SUP-2310',
      ticket: 'SUP-2310',
      requestedAt: 'Monday 21 December, 09:41',
      expiresHours: 24,
      approvalUrl: 'https://admin.area.example/approvals/8',
    } satisfies BackofficeApprovalProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      requester: 'Camille Roux',
      summary: 'supprimer le compte de Léa Martin',
      action: 'Supprimer le compte de Léa Martin, ses 4 AREA et son historique',
      reason: 'Demande RGPD de suppression, ticket SUP-2310',
      ticket: 'SUP-2310',
      requestedAt: 'Lundi 21 décembre, 09:41',
      expiresHours: 24,
      approvalUrl: 'https://admin.area.example/approbations/8',
    } satisfies BackofficeApprovalProps,
  },
  content: (props: BackofficeApprovalProps, lang, text) => ({
    subject: fill(text.subject, { summary: props.summary }),
    preview: fill(text.preview, { requester: props.requester, ticket: props.ticket }),
    tone: 'action',
    icon: 'stamp',
    footer: { kind: 'backoffice' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{rich(text.lead, { requester: props.requester })}</MailText>
        <MailDataBox
          rows={[
            { label: text.action, value: props.action },
            { label: text.reason, value: props.reason },
            { label: text.requested, value: props.requestedAt },
            {
              label: text.expires,
              value: fill(text.inHours, { duration: amount(lang, 'hours', props.expiresHours) }),
            },
          ]}
        />
        <MailButton href={props.approvalUrl} icon="arrowRight">
          {text.button}
        </MailButton>
        <MailText>{text.rule}</MailText>
      </>
    ),
  }),
});
