import { palette } from '@area/ui-tokens';
import { type CSSProperties, Fragment, type ReactNode } from 'react';
import { Button, Column, Heading, Link, Row, Section, Text } from 'react-email';
import { colors, fonts, radii } from '../theme.ts';
import { safeUrl } from '../url.ts';
import { Icon } from './Icon.tsx';
import type { IconName } from './icons.ts';
import { MailWord } from './MailWord.tsx';

const paragraph: CSSProperties = {
  margin: 0,
  fontFamily: fonts.body,
  fontSize: 16,
  lineHeight: '25px',
  color: colors.ink,
  textWrap: 'pretty',
};

/** One block of the body, 18px under the previous one. */
export function Block({ children }: { children: ReactNode }) {
  return (
    <Section>
      <Row>
        <Column style={{ paddingTop: 18 }}>{children}</Column>
      </Row>
    </Section>
  );
}

/** The title of the email: one per email, in the poster face. */
export function MailTitle({ children }: { children: ReactNode }) {
  return (
    <Block>
      <Heading
        as="h1"
        className="a-title a-ink"
        style={{
          margin: 0,
          fontFamily: fonts.title,
          fontWeight: 900,
          fontStretch: '66%',
          fontSize: 46,
          lineHeight: '45px',
          letterSpacing: '-0.01em',
          color: colors.ink,
        }}
      >
        {children}
      </Heading>
    </Block>
  );
}

/** A paragraph. `lead` marks the opening sentence, which says what happened. */
export function MailText({ children, lead = false }: { children: ReactNode; lead?: boolean }) {
  return (
    <Block>
      <Text className="a-ink" style={{ ...paragraph, fontWeight: lead ? 500 : 400 }}>
        {children}
      </Text>
    </Block>
  );
}

/** Variants of the call to action: an ordinary action, a security alert, a secondary one. */
export type ButtonVariant = 'primary' | 'alert' | 'ghost';

const buttonColors: Record<ButtonVariant, { background: string; color: string }> = {
  primary: { background: colors.accent, color: colors.onAccent },
  alert: { background: palette.grenadine, color: palette.cassis },
  ghost: { background: colors.s2, color: colors.ink },
};

const buttonIcons: Record<ButtonVariant, 'on-accent' | 'cassis' | 'ink'> = {
  primary: 'on-accent',
  alert: 'cassis',
  ghost: 'ink',
};

/** The call to action, 52px high; full width on a phone. */
export function MailButton({
  href,
  children,
  icon,
  variant = 'primary',
}: {
  href: string;
  children: ReactNode;
  icon?: IconName;
  variant?: ButtonVariant;
}) {
  const { background, color } = buttonColors[variant];
  return (
    <Block>
      <Button
        href={safeUrl(href)}
        className={variant === 'ghost' ? 'a-cta a-soft a-ink' : 'a-cta'}
        style={{
          backgroundColor: background,
          color,
          borderRadius: radii.pill,
          // The label of the button is 19.2px high: 52px in all.
          padding: '17px 26px 16px',
          fontFamily: fonts.body,
          fontSize: 16,
          fontWeight: 700,
          lineHeight: '16px',
          textDecoration: 'none',
        }}
      >
        {children}
        {icon ? (
          <Icon
            name={icon}
            color={buttonIcons[variant]}
            style={{ verticalAlign: 'top', margin: '-1px 0 -1px 10px' }}
          />
        ) : null}
      </Button>
    </Block>
  );
}

/** The address in clear, for when the button does not work. */
export function MailFallbackLink({ href, label }: { href: string; label: string }) {
  const url = safeUrl(href);
  return (
    <Block>
      <Text className="a-muted" style={{ ...paragraph, color: colors.ink2 }}>
        {label}{' '}
        <Link
          href={url}
          style={{
            color: 'inherit',
            textDecoration: 'underline',
            wordBreak: 'break-word',
            overflowWrap: 'anywhere',
          }}
        >
          {url}
        </Link>
      </Text>
    </Block>
  );
}

/** The facts the reader will check, as labelled rows. */
export function MailDataBox({ rows }: { rows: readonly { label: string; value: ReactNode }[] }) {
  const cell: CSSProperties = {
    fontFamily: fonts.body,
    fontSize: 15,
    lineHeight: '21px',
    textAlign: 'left',
    verticalAlign: 'top',
  };
  return (
    <Block>
      <table
        className="a-data a-soft"
        width="100%"
        cellPadding={0}
        cellSpacing={0}
        style={{
          backgroundColor: colors.s2,
          borderRadius: radii.box,
          borderCollapse: 'separate',
          padding: '12px 18px',
        }}
      >
        <tbody>
          {rows.map(({ label, value }) => (
            <tr key={label}>
              <th
                scope="row"
                className="a-label a-muted"
                style={{
                  ...cell,
                  width: 142,
                  padding: '4px 14px 4px 0',
                  fontWeight: 400,
                  color: colors.ink2,
                }}
              >
                {label}
              </th>
              <td
                className="a-value a-ink"
                style={{
                  ...cell,
                  padding: '4px 0',
                  fontWeight: 600,
                  color: colors.ink,
                  wordBreak: 'break-word',
                }}
              >
                {value}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </Block>
  );
}

/** A short advice under a rule, with its icon. */
export function MailNote({ icon, children }: { icon: IconName; children: ReactNode }) {
  return (
    <Block>
      <Section className="a-line" style={{ borderTop: `1px solid ${colors.line}` }}>
        <Row>
          <Column
            className="a-muted"
            style={{ width: 28, paddingTop: 16, verticalAlign: 'top', color: colors.ink2 }}
          >
            <Icon name={icon} color="ink2" />
          </Column>
          <Column style={{ paddingTop: 16, verticalAlign: 'top' }}>
            <Text
              className="a-muted"
              style={{ ...paragraph, fontSize: 14, lineHeight: '21px', color: colors.ink2 }}
            >
              {children}
            </Text>
          </Column>
        </Row>
      </Section>
    </Block>
  );
}

/** A one-time code, large enough to copy at a glance. */
export function MailCode({ code }: { code: string }) {
  return (
    <Block>
      <table role="presentation" cellPadding={0} cellSpacing={0}>
        <tbody>
          <tr>
            <td
              className="a-soft a-ink"
              style={{
                backgroundColor: colors.s2,
                borderRadius: 22,
                padding: '18px 22px',
                fontFamily: fonts.title,
                fontWeight: 900,
                fontStretch: '80%',
                fontSize: 64,
                lineHeight: '64px',
                letterSpacing: '0.08em',
                fontVariantNumeric: 'tabular-nums',
                color: colors.ink,
              }}
            >
              {code}
            </td>
          </tr>
        </tbody>
      </table>
    </Block>
  );
}

/**
 * Lines of facts or steps, each with a decorative icon. When the icon says something the text does
 * not (a status), `word` says it to screen readers and in the plain text email.
 */
export function MailList({
  items,
}: {
  items: readonly { icon: IconName; word?: string; text: string }[];
}) {
  return (
    <Block>
      {items.map(({ icon, word, text }, index) => (
        <Section key={text} style={{ paddingTop: index === 0 ? 0 : 10 }}>
          <Row>
            <Column
              className="a-icon a-ink"
              style={{ width: 28, verticalAlign: 'top', color: colors.ink }}
            >
              <Icon name={icon} color="ink" />
            </Column>
            <Column style={{ verticalAlign: 'top' }}>
              <Text className="a-ink" style={{ ...paragraph, fontSize: 15, lineHeight: '22px' }}>
                {word === undefined ? null : <MailWord>{word}</MailWord>}
                {text}
              </Text>
            </Column>
          </Row>
        </Section>
      ))}
    </Block>
  );
}

/** Three figures side by side; one under the other on a phone. */
export function MailStats({ items }: { items: readonly { value: string; label: string }[] }) {
  return (
    <Block>
      <table
        role="presentation"
        width="100%"
        cellPadding={0}
        cellSpacing={0}
        style={{ tableLayout: 'fixed' }}
      >
        <tbody>
          <tr>
            {items.flatMap(({ value, label }, index) => [
              index > 0 ? (
                <td key={`gap-${label}`} className="a-gap" style={{ width: 10 }} />
              ) : null,
              <td
                key={label}
                className="a-stat a-soft"
                style={{
                  backgroundColor: colors.s2,
                  borderRadius: radii.box,
                  padding: '14px 16px',
                  verticalAlign: 'top',
                }}
              >
                <div
                  className="a-ink"
                  style={{
                    fontFamily: fonts.title,
                    fontWeight: 900,
                    fontStretch: '70%',
                    fontSize: 40,
                    lineHeight: '40px',
                    color: colors.ink,
                  }}
                >
                  {value}
                </div>
                <div
                  className="a-muted"
                  style={{
                    paddingTop: 4,
                    fontFamily: fonts.body,
                    fontWeight: 500,
                    fontSize: 13,
                    lineHeight: '17px',
                    color: colors.ink2,
                  }}
                >
                  {label}
                </div>
              </td>,
            ])}
          </tr>
        </tbody>
      </table>
    </Block>
  );
}

/** Keeps the line breaks of a text; each line is keyed by where it starts. */
function withBreaks(text: string): ReactNode {
  let start = 0;
  return text.split(/\r\n|\r|\n/).map((line) => {
    const at = start;
    start += line.length + 1;
    return (
      <Fragment key={at}>
        {at > 0 ? <br /> : null}
        {line}
      </Fragment>
    );
  });
}

/** Text written by a person or about to be sent: quoted, never interpreted. */
export function MailQuote({ children }: { children: string }) {
  return (
    <Block>
      <blockquote
        className="a-soft a-ink"
        style={{
          margin: 0,
          padding: '14px 18px',
          borderRadius: radii.box,
          backgroundColor: colors.s2,
          fontFamily: fonts.body,
          fontWeight: 500,
          fontSize: 15,
          lineHeight: '23px',
          color: colors.ink,
          wordBreak: 'break-word',
        }}
      >
        {withBreaks(children)}
      </blockquote>
    </Block>
  );
}
