package mail

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/simonpratt/roster-mate/apps/server/internal/store"
)

// DefaultDelay is how long a Mailer waits after the last import sync before sending, so an
// import that took several sync batches sends one email.
const DefaultDelay = 30 * time.Second

// DefaultInterval is how often a started Mailer looks for unsent shift changes, and DefaultQuiet
// how old the newest must be before they are emailed, so a run of edits sends one email.
const (
	DefaultInterval = 10 * time.Minute
	DefaultQuiet    = 5 * time.Minute
)

// unsentLimit is how long a change may wait before it is too old to email, so turning email on
// doesn't send a backlog.
const unsentLimit = 24 * time.Hour

// Mailer sends the roster email once an import's shift changes have synced (ADR 0005) and, once
// started, a roster changes email for later ones (ADR 0006). There is one per process, and only
// when email is on. Its methods are safe for concurrent use.
type Mailer struct {
	// Delay is the wait after the latest ImportSynced (DefaultDelay). Set it before first use.
	Delay time.Duration
	// Interval and Quiet pace the roster changes email (DefaultInterval, DefaultQuiet). Set them
	// before Start.
	Interval, Quiet time.Duration
	// Now is the clock for today and the send record (time.Now, in TZ).
	Now func() time.Time

	st     *store.Store
	sender Sender
	from   string
	log    *slog.Logger

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	sendMu sync.Mutex // held while sending, so the two emails never overlap

	mu          sync.Mutex
	first, last string // the pending span; "" when nothing is pending
	timer       *time.Timer
	gen         int // bumped by each ImportSynced, so a superseded timer does nothing
	closed      bool
}

// NewMailer returns a mailer that reads recipients and shifts from st and sends from from.
func NewMailer(st *store.Store, sender Sender, from string, log *slog.Logger) *Mailer {
	ctx, cancel := context.WithCancel(context.Background())
	return &Mailer{
		Delay: DefaultDelay, Interval: DefaultInterval, Quiet: DefaultQuiet, Now: time.Now,
		st: st, sender: sender, from: from, log: log, ctx: ctx, cancel: cancel,
	}
}

// ImportSynced widens the pending span to cover first..last (YYYY-MM-DD) and restarts the delay.
func (m *Mailer) ImportSynced(first, last string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	if m.first == "" || first < m.first {
		m.first = first
	}
	if last > m.last {
		m.last = last
	}
	if m.timer != nil {
		m.timer.Stop()
	}
	m.gen++
	gen := m.gen
	m.timer = time.AfterFunc(m.Delay, func() { m.fire(gen) })
}

// Close stops the ticker and a pending timer, cancels a send in progress and waits for it. A
// pending roster email is left to the next start's ticker, since its changes are still unsent.
func (m *Mailer) Close() {
	m.mu.Lock()
	m.closed = true
	if m.timer != nil {
		m.timer.Stop()
	}
	if m.first != "" {
		m.log.Info("roster email deferred at shutdown", "first", m.first, "last", m.last)
		m.first, m.last = "", ""
	}
	m.mu.Unlock()
	m.cancel()
	m.wg.Wait()
}

func (m *Mailer) fire(gen int) {
	m.mu.Lock()
	if m.closed || gen != m.gen || m.first == "" {
		m.mu.Unlock()
		return
	}
	first, last := m.first, m.last
	m.first, m.last, m.timer = "", "", nil
	m.wg.Add(1)
	m.mu.Unlock()
	defer m.wg.Done()
	m.sendMu.Lock()
	defer m.sendMu.Unlock()
	if _, err := m.sendRoster(first, last); err != nil {
		m.log.Error("roster email", "first", first, "last", last, "err", err)
	}
}

// Start runs tick every Interval until Close.
func (m *Mailer) Start() {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		t := time.NewTicker(m.Interval)
		defer t.Stop()
		for {
			select {
			case <-m.ctx.Done():
				return
			case <-t.C:
				m.tick()
			}
		}
	}()
}

// tick emails the unsent shift changes once they have settled (ADR 0006). Unsent import changes
// mean their roster email was lost or reached nobody, so it goes again first; what it doesn't
// cover goes in one roster changes email.
func (m *Mailer) tick() {
	m.sendMu.Lock()
	defer m.sendMu.Unlock()
	if err := m.sendUnsent(); err != nil && m.ctx.Err() == nil {
		m.log.Error("roster changes email", "err", err)
	}
}

func (m *Mailer) sendUnsent() error {
	now := m.Now()
	if err := m.st.ExpireUnsent(m.ctx, now.Add(-unsentLimit), now); err != nil {
		return err
	}
	changes, err := m.settled(now)
	if err != nil || len(changes) == 0 {
		return err
	}
	if first, last, ok := importSpan(changes); ok {
		if reached, err := m.sendRoster(first, last); err != nil || !reached {
			return err
		}
		if changes, err = m.settled(now); err != nil || len(changes) == 0 {
			return err
		}
	}
	return m.sendChanges(changes, now)
}

// settled returns the unsent changes, or none while the newest is younger than Quiet: more may
// be coming, and they belong in the same email.
func (m *Mailer) settled(now time.Time) ([]store.UnsentChange, error) {
	changes, err := m.st.UnsentChanges(m.ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range changes {
		if now.Sub(c.RecordedAt) < m.Quiet {
			return nil, nil
		}
	}
	return changes, nil
}

// importSpan is the first and last date of the import's changes, and false when there are none.
func importSpan(changes []store.UnsentChange) (first, last string, ok bool) {
	for _, c := range changes {
		if !c.Import {
			continue
		}
		if !ok || c.Date < first {
			first = c.Date
		}
		if !ok || c.Date > last {
			last = c.Date
		}
		ok = true
	}
	return first, last, ok
}

// sendChanges emails every recipient the net effect of changes (in rev order, at least one), and
// marks them unless the email reached nobody.
func (m *Mailer) sendChanges(changes []store.UnsentChange, now time.Time) error {
	first, last := changes[0].Date, changes[0].Date
	for _, c := range changes {
		first, last = min(first, c.Date), max(last, c.Date)
	}
	rev := changes[len(changes)-1].Rev
	if net := netChanges(changes, now.Format(dateLayout)); len(net) > 0 {
		e := BuildChangesEmail(net, now)
		html, text, err := RenderChanges(e)
		if err != nil {
			return err
		}
		reached, err := m.deliver("roster changes email", net[0].Date, net[len(net)-1].Date, e.Subject, html, text, now)
		if err != nil || !reached {
			return err
		}
	}
	return m.st.MarkEmailed(context.WithoutCancel(m.ctx), first, last, rev, now)
}

// sendRoster emails every recipient the whole weeks covering first..last, and marks every unsent
// change in them, whatever its source. It reports false, marking nothing, when the email reached
// nobody. Callers hold sendMu.
func (m *Mailer) sendRoster(first, last string) (reached bool, err error) {
	first, last = weekStart(first), weekEnd(last)
	shifts, rev, err := m.st.ShiftsBetween(m.ctx, first, last)
	if err != nil {
		return false, err
	}
	now := m.Now()
	e := BuildRosterEmail(first, last, shifts, now)
	html, text, err := Render(e)
	if err != nil {
		return false, err
	}
	reached, err = m.deliver("roster email", first, last, e.Subject, html, text, now)
	if err != nil || !reached {
		return false, err
	}
	return true, m.st.MarkEmailed(context.WithoutCancel(m.ctx), first, last, rev, now)
}

// deliver sends one message to each recipient, then logs and records the outcome under what. It
// reports whether the email needs no retry: someone got it, or there is nobody to send it to
// (which is neither logged nor recorded).
func (m *Mailer) deliver(what, first, last, subject, html, text string, now time.Time) (bool, error) {
	recipients, err := m.st.Recipients(m.ctx)
	if err != nil {
		return false, err
	}
	if len(recipients) == 0 {
		return true, nil
	}
	sent, failed := 0, 0
	for _, r := range recipients {
		err := m.sender.Send(m.ctx, Message{From: m.from, To: r.Email, Subject: subject, HTML: html, Text: text})
		if err != nil {
			failed++
			m.log.Warn(what+" send failed", "err", err)
			continue
		}
		sent++
	}
	m.log.Info(what, "first", first, "last", last, "sent", sent, "failed", failed)
	// Record even when Close cancelled the sends, so the screen shows what went out. A failure to
	// record must not leave the changes unsent, or they would be emailed again.
	rec := store.RosterEmailSend{SentAt: now.UnixMilli(), FirstDate: first, LastDate: last, Recipients: sent, OK: failed == 0}
	if err := m.st.RecordRosterEmail(context.WithoutCancel(m.ctx), rec); err != nil {
		m.log.Error(what, "first", first, "last", last, "err", err)
	}
	return sent > 0, nil
}

// weekStart is the Monday on or before date; weekEnd the Sunday on or after. Both work on the
// calendar date (parsed as UTC midnight, so no zone or DST can move it).
func weekStart(date string) string {
	d, err := time.Parse(dateLayout, date)
	if err != nil {
		return date
	}
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)).Format(dateLayout)
}

func weekEnd(date string) string {
	d, err := time.Parse(dateLayout, date)
	if err != nil {
		return date
	}
	return d.AddDate(0, 0, (7-int(d.Weekday()))%7).Format(dateLayout)
}
