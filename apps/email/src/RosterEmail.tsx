import { Column, Heading, Row, Section, Text } from 'react-email';
import { Chip, EmailCard, ink, line, muted, sans, t, text } from './shared.tsx';

// The roster email (docs/ux-spec.md §6.8, docs/designs/RosterEmailMessage*.dc.html), rendered once
// into a Go html/template by write.ts.
export function RosterEmail() {
  return (
    <EmailCard
      eyebrow="New roster"
      note="A Night shift is listed on the date it starts. Shifts can still change after a roster comes out."
      sentBy="Sent by Roster Mate when a new roster was imported."
    >
      <Heading as="h1" style={{ ...text, marginTop: '6px', fontSize: '24px', lineHeight: '30px', fontWeight: 700, color: ink }}>
        {t('.Range')}
      </Heading>
      <Text style={{ ...text, marginTop: '8px', fontSize: '15px', lineHeight: '22px', color: muted }}>{t('.Summary')}</Text>

      {t('range .Weeks')}
      <Heading as="h2" style={{ ...text, margin: '24px 0 8px', fontSize: '15px', lineHeight: '22px', fontWeight: 700, color: ink }}>
        {t('.Title')}
      </Heading>
      <Section style={{ border: `1px solid ${line}`, borderRadius: '10px', borderCollapse: 'separate', overflow: 'hidden' }}>
        {t('range .Rows')}
        <Row style={{ backgroundColor: t('.RowBg'), borderTop: t('.RowLine') }}>
          <Column style={{ width: '96px', height: '32px', padding: '6px 0 6px 12px', fontFamily: sans, fontSize: '15px', color: t('.DateFg') }}>
            {t('.Date')}
          </Column>
          <Column style={{ width: '34px', padding: '6px 0 6px 12px' }}>
            <Chip code=".Code" bg=".ChipBg" fg=".ChipFg" border=".ChipLine" />
          </Column>
          <Column style={{ padding: '6px 12px', fontFamily: sans, fontSize: '15px', fontWeight: t('.LabelWeight'), color: t('.LabelFg') }}>
            {t('.Label')}
          </Column>
        </Row>
        {t('end')}
      </Section>
      {t('end')}
    </EmailCard>
  );
}
