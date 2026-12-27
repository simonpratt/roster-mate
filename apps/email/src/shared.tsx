import type { CSSProperties, ReactNode } from 'react';
import { Body, Container, Head, Hr, Html, Preview, Text } from 'react-email';

// What both emails share: the page, card and footer, and the shift chip. Every dynamic part is a
// template action written as literal text, and Go (apps/server/internal/mail) precomputes every
// value, colours included: React escapes quotes, so no action may contain a string literal. Each
// style hole is a whole CSS property value. Light only, with inline styles, tables and system fonts.

export const sans = "-apple-system, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif";
const mono = 'ui-monospace, Menlo, Consolas, monospace';
export const ink = '#16181D';
export const muted = '#5B6270';
const faint = '#6B7280';
export const line = '#E3E6EA';

/** A Go template action, such as `.Subject` or `range .Weeks`, as literal text. */
export const t = (action: string) => `{{${action}}}`;

export const text: CSSProperties = { margin: 0, fontFamily: sans };

/** The white card on its page, with the eyebrow above the content and the notes below it. */
export function EmailCard(props: { eyebrow: string; note: string; sentBy: string; children: ReactNode }) {
  return (
    <Html lang="en" dir="ltr">
      <Head>
        <meta name="color-scheme" content="light" />
        <meta name="supported-color-schemes" content="light" />
        <title>{t('.Subject')}</title>
      </Head>
      <Body style={{ margin: 0, padding: '32px 0', backgroundColor: '#F3F4F6', color: ink, colorScheme: 'light', fontFamily: sans }}>
        <Preview useTitleTag={false}>{t('.Preheader')}</Preview>
        <Container
          style={{
            maxWidth: '560px',
            backgroundColor: '#FFFFFF',
            border: `1px solid ${line}`,
            borderRadius: '12px',
            borderCollapse: 'separate',
            padding: '24px 20px',
          }}
        >
          <Text style={{ ...text, fontSize: '13px', lineHeight: '18px', fontWeight: 600, letterSpacing: '0.04em', textTransform: 'uppercase', color: muted }}>
            {props.eyebrow}
          </Text>
          {props.children}
          <Text style={{ ...text, marginTop: '24px', fontSize: '13px', lineHeight: '20px', color: muted }}>{props.note}</Text>
          <Hr style={{ margin: '12px 0', border: 'none', borderTop: `1px solid ${line}` }} />
          <Text style={{ ...text, fontSize: '12px', lineHeight: '18px', color: faint }}>{props.sentBy}</Text>
        </Container>
      </Body>
    </Html>
  );
}

/** A shift code in its colours. Each prop is the Go field holding that value. */
export function Chip({ code, bg, fg, border }: { code: string; bg: string; fg: string; border: string }) {
  return (
    <div
      style={{
        width: '32px',
        height: '24px',
        border: '1px solid',
        borderColor: t(border),
        borderRadius: '6px',
        backgroundColor: t(bg),
        color: t(fg),
        fontFamily: mono,
        fontSize: '14px',
        lineHeight: '24px',
        fontWeight: 700,
        textAlign: 'center',
      }}
    >
      {t(code)}
    </div>
  );
}
