import type { ReactNode } from 'react';
import { Body, Column, Container, Head, Html, Preview, Row, Section, Text } from 'react-email';
import { BrandContext, brandUrl } from '../assets.ts';
import { POSTER_FONT_FILE, type Tone } from '../drawings.ts';
import type { Lang } from '../lang.ts';
import { locales } from '../locales/index.ts';
import { rich } from '../text.tsx';
import { colors, fonts, radii, styleSheet } from '../theme.ts';
import { MailDrop } from './Drop.tsx';
import type { IconName } from './icons.ts';
import { MailLogo } from './Logo.tsx';

/** Why the reader gets the email, with the settings link where the email can be turned off. */
export type FooterSpec =
  | { kind: 'security' | 'team' | 'backoffice' }
  | { kind: 'area'; preferencesUrl: string }
  | { kind: 'service'; statusUrl: string }
  | { kind: 'beta'; leaveUrl: string }
  | { kind: 'summary'; unsubscribeUrl: string; preferencesUrl: string };

function footerText(lang: Lang, footer: FooterSpec): ReactNode {
  const text = locales[lang].common.footer;
  switch (footer.kind) {
    case 'area':
      return rich(text.area, {}, footer.preferencesUrl);
    case 'service':
      return rich(text.service, {}, footer.statusUrl);
    case 'beta':
      return rich(text.beta, {}, footer.leaveUrl);
    case 'summary':
      return (
        <>
          {rich(text.summaryStop, {}, footer.unsubscribeUrl)} ·{' '}
          {rich(text.summarySettings, {}, footer.preferencesUrl)}
        </>
      );
    default:
      return text[footer.kind];
  }
}

export interface MailLayoutProps {
  lang: Lang;
  subject: string;
  /** Shown by the inbox after the subject. */
  preview: string;
  tone: Tone;
  icon: IconName;
  footer: FooterSpec;
  /** Postal address of the sender. */
  address: string;
  /** Where the web client is served: images and font are loaded from its brand/ folder. */
  assetsUrl: string;
  children: ReactNode;
}

const footStyle = {
  margin: 0,
  fontFamily: fonts.body,
  fontSize: 12.5,
  lineHeight: '19.4px',
  color: colors.ink2,
};

/** The single template of every email: head, body blocks and footer, 600px wide. */
export function MailLayout({
  lang,
  subject,
  preview,
  tone,
  icon,
  footer,
  address,
  assetsUrl,
  children,
}: MailLayoutProps) {
  const brand = brandUrl(assetsUrl);
  return (
    <BrandContext value={brand}>
      <Html lang={lang} dir="ltr">
        <Head>
          <meta name="color-scheme" content="light dark" />
          <meta name="supported-color-schemes" content="light dark" />
          <title>{subject}</title>
          <style>{styleSheet(`${brand}/${POSTER_FONT_FILE}`)}</style>
        </Head>
        <Body
          className="a-ground"
          style={{
            margin: 0,
            padding: 0,
            backgroundColor: colors.ground,
            WebkitFontSmoothing: 'antialiased',
          }}
        >
          <Preview useTitleTag={false}>{preview}</Preview>
          <Section className="a-ground" style={{ backgroundColor: colors.ground }}>
            <Row>
              <Column className="a-ground" style={{ padding: '32px 12px' }}>
                <span data-mso="open" />
                <Container
                  className="a-card"
                  style={{
                    maxWidth: 600,
                    backgroundColor: colors.s1,
                    borderRadius: radii.card,
                    overflow: 'hidden',
                    letterSpacing: '-0.008em',
                  }}
                >
                  <Section>
                    <Row>
                      <Column className="a-head" style={{ padding: '26px 40px 0' }}>
                        <Section>
                          <Row>
                            <Column
                              className="a-ink"
                              // The type is that of the word shown where the logo image is blocked.
                              style={{
                                fontFamily: fonts.title,
                                fontWeight: 900,
                                fontStretch: '80%',
                                fontSize: 27,
                                letterSpacing: '0.06em',
                                color: colors.ink,
                              }}
                            >
                              <MailLogo />
                            </Column>
                            <Column align="right" style={{ width: 40 }}>
                              <MailDrop tone={tone} icon={icon} />
                            </Column>
                          </Row>
                        </Section>
                      </Column>
                    </Row>
                    <Row>
                      <Column className="a-body" style={{ padding: '12px 40px 36px' }}>
                        {children}
                      </Column>
                    </Row>
                    <Row>
                      <Column
                        className="a-foot a-soft"
                        style={{
                          padding: '22px 40px 28px',
                          backgroundColor: colors.s2,
                          borderRadius: `0 0 ${radii.card}px ${radii.card}px`,
                        }}
                      >
                        <Text className="a-muted" style={footStyle}>
                          {footerText(lang, footer)}
                        </Text>
                        <Text className="a-muted" style={{ ...footStyle, paddingTop: 8 }}>
                          {address}
                        </Text>
                      </Column>
                    </Row>
                  </Section>
                </Container>
                <span data-mso="close" />
              </Column>
            </Row>
          </Section>
        </Body>
      </Html>
    </BrandContext>
  );
}
