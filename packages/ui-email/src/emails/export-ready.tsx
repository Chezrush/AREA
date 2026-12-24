import { MailButton, MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { number, plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** The data export of an account is ready. */
export interface ExportReadyProps extends BrandProps {
  areaCount: number;
  historyDays: number;
  fileName: string;
  fileSize: string;
  validDays: number;
  validUntil: string;
  downloadUrl: string;
}

export default defineMail({
  id: 'exportReady',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      areaCount: 4,
      historyDays: 90,
      fileName: 'area-lea-martin-2026-12-21.zip',
      fileSize: '2.4 MB',
      validDays: 7,
      validUntil: '28 December',
      downloadUrl: 'https://area.example/export',
    } satisfies ExportReadyProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      areaCount: 4,
      historyDays: 90,
      fileName: 'area-lea-martin-2026-12-21.zip',
      fileSize: '2,4 Mo',
      validDays: 7,
      validUntil: '28 décembre',
      downloadUrl: 'https://area.example/export',
    } satisfies ExportReadyProps,
  },
  content: (props: ExportReadyProps, lang, text) => ({
    subject: text.subject,
    preview: fill(text.preview, { duration: amount(lang, 'days', props.historyDays) }),
    tone: 'done',
    icon: 'download',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>
          {fill(plural(lang, props.historyDays, text.lead), {
            count: props.areaCount,
            days: number(lang, props.historyDays),
          })}
        </MailText>
        <MailDataBox
          rows={[
            { label: text.file, value: props.fileName },
            { label: text.size, value: props.fileSize },
            {
              label: text.validFor,
              value: fill(text.validity, {
                duration: amount(lang, 'days', props.validDays),
                date: props.validUntil,
              }),
            },
          ]}
        />
        <MailButton href={props.downloadUrl} icon="download">
          {text.button}
        </MailButton>
        <MailNote icon="lock">{text.note}</MailNote>
      </>
    ),
  }),
});
