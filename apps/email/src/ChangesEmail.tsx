import { Column, Heading, Row, Section } from 'react-email';
import { Chip, EmailCard, ink, line, muted, sans, t, text } from './shared.tsx';

// The roster changes email (docs/ux-spec.md §6.9, docs/designs/RosterChangesMessage.dc.html),
// rendered once into a Go html/template by write.ts.
export function ChangesEmail() {
  return (
    <EmailCard
      eyebrow="Roster changes"
      note="A Night shift is listed on the date it starts."
      sentBy="Sent by Roster Mate when shifts changed."
    >
      <Heading as="h1" style={{ ...text, margin: '6px 0 16px', fontSize: '24px', lineHeight: '30px', fontWeight: 700, color: ink }}>
        {t('.Heading')}
      </Heading>
      <Section style={{ border: `1px solid ${line}`, borderRadius: '10px', borderCollapse: 'separate', overflow: 'hidden' }}>
        {t('range .Rows')}
        <Row style={{ borderTop: t('.RowLine') }}>
          <Column style={{ width: '84px', height: '32px', padding: '6px 0 6px 12px', fontFamily: sans, fontSize: '15px', color: ink }}>
            {t('.Date')}
          </Column>
          <Column style={{ width: '34px', padding: '6px 0 6px 8px' }}>
            <Chip code=".FromCode" bg=".FromBg" fg=".FromFg" border=".FromLine" />
          </Column>
          <Column style={{ width: '24px', padding: '6px 0', fontFamily: sans, fontSize: '15px', textAlign: 'center', color: muted }}>→</Column>
          <Column style={{ width: '34px', padding: '6px 0' }}>
            <Chip code=".ToCode" bg=".ToBg" fg=".ToFg" border=".ToLine" />
          </Column>
          <Column style={{ padding: '6px 12px', fontFamily: sans, fontSize: '15px', fontWeight: 600, color: ink }}>{t('.Label')}</Column>
        </Row>
        {t('end')}
      </Section>
    </EmailCard>
  );
}
