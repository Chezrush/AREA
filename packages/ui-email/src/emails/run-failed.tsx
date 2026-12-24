import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** A run of an AREA failed. */
export interface RunFailedProps extends BrandProps {
  area: string;
  step: number;
  total: number;
  when: string;
  stepName: string;
  service: string;
  /** The error message of the service. */
  error: string;
  done: readonly string[];
  notDone: readonly string[];
  runUrl: string;
  preferencesUrl: string;
  /** One sentence for the inbox preview, instead of the general one. */
  highlight?: string;
}

export default defineMail({
  id: 'runFailed',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'Release announcement',
      step: 4,
      total: 6,
      when: 'this morning at 09:10',
      stepName: 'Send an email (Gmail)',
      service: 'Gmail',
      error: 'Recipient refused: testers@studio-lea.example does not exist',
      done: ['GitHub', 'the condition', 'Discord'],
      notDone: ['Gmail', 'Google Calendar', 'To Do'],
      runUrl: 'https://area.example/runs/42',
      preferencesUrl: 'https://area.example/settings/emails',
      highlight: 'Gmail refused the email to the testers.',
    } satisfies RunFailedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'Publication d’une release',
      step: 4,
      total: 6,
      when: 'ce matin à 09:10',
      stepName: 'Envoyer un mail (Gmail)',
      service: 'Gmail',
      error: 'Destinataire refusé : testeurs@studio-lea.example n’existe pas',
      done: ['GitHub', 'la condition', 'Discord'],
      notDone: ['Gmail', 'Google Calendar', 'To Do'],
      runUrl: 'https://area.example/executions/42',
      preferencesUrl: 'https://area.example/reglages/e-mails',
      highlight: 'Gmail a refusé l’envoi aux testeurs.',
    } satisfies RunFailedProps,
  },
  content: (props: RunFailedProps, _lang, text) => {
    const { area, step, total, service } = props;
    return {
      subject: fill(text.subject, { area }),
      preview: props.highlight ?? fill(text.preview, { service }),
      tone: 'alert',
      icon: 'alert',
      footer: { kind: 'area', preferencesUrl: props.preferencesUrl },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { area, step, total, when: props.when })}</MailText>
          <MailDataBox
            rows={[
              { label: text.step, value: `${step} · ${props.stepName}` },
              { label: fill(text.said, { service }), value: props.error },
              ...(props.done.length === 0
                ? []
                : [{ label: text.done, value: props.done.join(', ') }]),
              ...(props.notDone.length === 0
                ? []
                : [{ label: text.notDone, value: props.notDone.join(', ') }]),
            ]}
          />
          <MailButton href={props.runUrl} icon="arrowRight">
            {text.button}
          </MailButton>
          <MailText>{fill(text.retry, { step })}</MailText>
        </>
      ),
    };
  },
});
