package mail

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/simonpratt/roster-mate/apps/server/internal/store"
)

// edit applies one shift edit as a sync received at at would; editedAt is the phone's clock.
func (env *mailerEnv) edit(t *testing.T, at time.Time, date, code, source string) {
	t.Helper()
	env.st.Now = func() time.Time { return at }
	env.edits++
	if _, err := env.st.ApplyAndPull(context.Background(), 0, store.Push{Shifts: []store.Change{
		{Date: date, Code: &code, EditedAt: int64(env.edits), Source: source},
	}}); err != nil {
		t.Fatal(err)
	}
}

// tickAt runs one tick with the clock at at, and returns the subjects of the emails it sent.
func (env *mailerEnv) tickAt(at time.Time) []string {
	before := len(env.fake.Emails())
	env.m.Now = func() time.Time { return at }
	env.m.tick()
	subjects := []string{}
	for _, e := range env.fake.Emails()[before:] {
		subjects = append(subjects, e.Subject)
	}
	return subjects
}

func (env *mailerEnv) unsent(t *testing.T) int {
	t.Helper()
	changes, err := env.st.UnsentChanges(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(changes)
}

func wantSubjects(t *testing.T, when string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%s sent %q; want %q", when, got, want)
	}
}

const minute = time.Minute

func TestTickSendsNothingUntilTheNewestChangeSettles(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	env.edit(t, today, "2026-11-03", "E", store.SourceSheet)
	env.edit(t, today.Add(7*minute), "2026-11-09", "X", store.SourceSheet)
	wantSubjects(t, "tick at 9 min", env.tickAt(today.Add(9*minute)))
	wantSubjects(t, "tick at 19 min", env.tickAt(today.Add(19*minute)), "Roster changes: 3 Nov – 9 Nov")
	text := env.fake.Emails()[0].Text
	for _, want := range []string{"2 shifts changed", "Tue 3 Nov: Not rostered → Early", "Mon 9 Nov: Not rostered → Day off"} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	if got := lastSend(t, env.st); got == nil || got.FirstDate != "2026-11-03" || got.LastDate != "2026-11-09" || got.Recipients != 1 || !got.OK {
		t.Errorf("record = %+v", got)
	}
	wantSubjects(t, "the next tick", env.tickAt(today.Add(29*minute)))
}

func TestTickSendsTheNetChangePerDate(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	for _, date := range []string{"2026-11-03", "2026-11-04"} {
		env.edit(t, today, date, "E", store.SourceSheet)
	}
	env.tickAt(today.Add(10 * minute))

	at := today.Add(11 * minute)
	env.edit(t, at, "2026-11-03", "L", store.SourceSheet)
	env.edit(t, at, "2026-11-03", "N", store.SourceSheet)
	env.edit(t, at, "2026-11-04", "L", store.SourceSheet)
	env.edit(t, at, "2026-11-04", "E", store.SourceSheet) // back where it started
	wantSubjects(t, "tick", env.tickAt(today.Add(20*minute)), "Roster changes: 3 Nov")
	text := env.fake.Emails()[1].Text
	if !strings.Contains(text, "Tue 3 Nov: Early → Night") || strings.Contains(text, "4 Nov") {
		t.Errorf("text = %s", text)
	}
	if n := env.unsent(t); n != 0 {
		t.Errorf("%d changes still unsent", n)
	}
}

func TestTickSettlesWithoutEmailing(t *testing.T) {
	for _, tc := range []struct {
		name, date string
		recipients []string
		wait       time.Duration
	}{
		{"a change to a past date", "2026-10-23", []string{"nan@example.com"}, 10 * minute},
		{"changes with no recipients", "2026-11-03", nil, 10 * minute},
		{"a change over a day old", "2026-11-03", []string{"nan@example.com"}, 25 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := newMailer(t, tc.recipients...)
			env.edit(t, today, tc.date, "E", store.SourceSheet)
			wantSubjects(t, "tick", env.tickAt(today.Add(tc.wait)))
			if n := env.unsent(t); n != 0 {
				t.Errorf("%d changes still unsent; want them handled", n)
			}
			if got := lastSend(t, env.st); got != nil {
				t.Errorf("record = %+v; want none", got)
			}
		})
	}
}

func TestTickEmailsAChangeToToday(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	env.edit(t, today, "2026-10-24", "E", store.SourceSheet)
	wantSubjects(t, "tick", env.tickAt(today.Add(10*minute)), "Roster changes: 24 Oct")
}

// The roster email covers a sheet edit in its weeks; one outside them still gets its own email.
func TestRosterEmailCoversEveryChangeInItsWeeks(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	env.edit(t, today, "2026-11-08", "X", store.SourceSheet)  // the import's Sunday
	env.edit(t, today, "2026-11-10", "L", store.SourceSheet)  // the week after
	env.edit(t, today, "2026-11-03", "E", store.SourceImport) // Tuesday
	env.m.ImportSynced("2026-11-03", "2026-11-03")
	waitFor(t, "the roster email's changes to be marked", func() bool { return env.unsent(t) == 1 })
	wantSubjects(t, "tick", env.tickAt(today.Add(10*minute)), "Roster changes: 10 Nov")
}

func TestTickSendsALostRosterEmailThenTheOtherChanges(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	env.edit(t, today, "2026-11-03", "E", store.SourceImport)
	env.edit(t, today, "2026-11-05", "D", store.SourceImport)
	env.edit(t, today, "2026-11-10", "L", store.SourceSheet)
	wantSubjects(t, "tick", env.tickAt(today.Add(10*minute)), "New roster: 2 Nov – 8 Nov", "Roster changes: 10 Nov")
	if n := env.unsent(t); n != 0 {
		t.Errorf("%d changes still unsent", n)
	}
}

func TestOnlyAnEmailThatReachedNobodyIsRetried(t *testing.T) {
	for _, source := range []string{store.SourceSheet, store.SourceImport} {
		env := newMailer(t, "bad@example.com", "worse@example.com")
		env.fake.Fail("bad@example.com")
		env.fake.Fail("worse@example.com")
		env.edit(t, today, "2026-11-03", "E", source)
		env.tickAt(today.Add(10 * minute))
		if n := env.unsent(t); n != 1 {
			t.Errorf("%s: unsent = %d after reaching nobody; want 1", source, n)
		}
		if got := lastSend(t, env.st); got == nil || got.OK {
			t.Errorf("%s: record = %+v; want a failure", source, got)
		}

		if err := env.st.ReplaceRecipients(context.Background(), []store.Recipient{{Email: "bad@example.com"}, {Email: "nan@example.com"}}); err != nil {
			t.Fatal(err)
		}
		if got := env.tickAt(today.Add(20 * minute)); len(got) != 1 {
			t.Errorf("%s: retry sent %q; want one email", source, got)
		}
		if n := env.unsent(t); n != 0 {
			t.Errorf("%s: unsent = %d after reaching one of two; want 0", source, n)
		}
	}
}

// editingSender syncs a further edit while the email is being sent.
type editingSender struct {
	Sender
	edit func()
}

func (s *editingSender) Send(ctx context.Context, m Message) error {
	if s.edit != nil {
		s.edit()
		s.edit = nil
	}
	return s.Sender.Send(ctx, m)
}

func TestAChangeSyncedDuringASendGoesInTheNextEmail(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	env.edit(t, today, "2026-11-03", "E", store.SourceSheet)
	env.m.sender = &editingSender{env.m.sender, func() {
		env.edit(t, today.Add(10*minute), "2026-11-03", "L", store.SourceSheet)
	}}
	wantSubjects(t, "first tick", env.tickAt(today.Add(10*minute)), "Roster changes: 3 Nov")
	wantSubjects(t, "second tick", env.tickAt(today.Add(20*minute)), "Roster changes: 3 Nov")
	if text := env.fake.Emails()[1].Text; !strings.Contains(text, "Tue 3 Nov: Early → Late") {
		t.Errorf("second email = %s", text)
	}
}

// Close cancels a send in progress rather than waiting out a slow Resend.
func TestCloseStopsAStartedMailerDuringASend(t *testing.T) {
	env := newMailer(t, "nan@example.com")
	hit := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // the server only notices a hang-up once the body is read
		close(hit)
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	env.m.sender = NewResend(srv.URL, "re_key")
	env.edit(t, today, "2026-11-03", "E", store.SourceSheet)
	env.m.Now = func() time.Time { return today.Add(10 * minute) }
	env.m.Interval = time.Millisecond
	env.m.Start()
	select {
	case <-hit:
	case <-time.After(5 * time.Second):
		t.Fatal("the ticker sent nothing")
	}
	start := time.Now()
	env.m.Close()
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("Close took %v", d)
	}
	if n := env.unsent(t); n != 1 {
		t.Errorf("unsent = %d after a cancelled send; want 1", n)
	}
}

func TestRenderChanges(t *testing.T) {
	e := BuildChangesEmail([]ChangedShift{
		{"2026-11-03", "E", "SE"}, {"2026-11-05", "", "N"}, {"2026-11-06", "D", "X"}, {"2027-01-02", "D", "E"},
	}, today)
	html, text, err := RenderChanges(e)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "ZgotmplZ") {
		t.Fatal("html contains ZgotmplZ: a template action was rejected")
	}
	for _, want := range []string{
		"<title>Roster changes: 3 Nov – 2 Jan 2027</title>", "4 shifts changed",
		"Tue 3 Nov: Early → SE, Thu 5 Nov: Not rostered → Night, Fri 6 Nov: Day → Day off<",
		">Early → SE<", ">–</div>", ">Sat 2 Jan<",
		"border-color:" + otherChip.line + ";border-radius:6px;background-color:" + otherChip.bg + ";color:" + otherChip.fg,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %q", want)
		}
	}
	if !strings.HasPrefix(text, e.Subject+"\n4 shifts changed\n\nTue 3 Nov: Early → SE\n") {
		t.Errorf("text = %s", text)
	}
	if one := BuildChangesEmail([]ChangedShift{{"2026-11-03", "E", "L"}}, today); one.Heading != "1 shift changed" {
		t.Errorf("heading = %q", one.Heading)
	}
}
