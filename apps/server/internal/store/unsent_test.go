package store

import (
	"context"
	"testing"
	"testing/fstest"
	"time"
)

func TestUnsentChangesGiveTheCodeBeforeEachAndTheCodeNow(t *testing.T) {
	s := openTemp(t)
	s.Now = func() time.Time { return time.UnixMilli(5_000_000) }
	syncPush(t, s, 0, Push{Shifts: []Change{{Date: "2026-11-03", Code: code("E"), EditedAt: 1, Source: SourceImport}}})
	syncPush(t, s, 0, Push{Shifts: []Change{{Date: "2026-11-03", Code: code("L"), EditedAt: 2, Source: SourceSheet}}})
	got, err := s.UnsentChanges(context.Background())
	if err != nil || len(got) != 2 {
		t.Fatalf("UnsentChanges = %+v, %v; want 2", got, err)
	}
	// recorded_at is the server's clock, not the phone's editedAt.
	at := time.UnixMilli(5_000_000)
	if want := (UnsentChange{1, "2026-11-03", "", "L", true, at}); got[0] != want {
		t.Errorf("first = %+v; want %+v", got[0], want)
	}
	if want := (UnsentChange{2, "2026-11-03", "E", "L", false, at}); got[1] != want {
		t.Errorf("second = %+v; want %+v", got[1], want)
	}
}

func TestMarkEmailedKeepsLaterRevsAndOtherDatesUnsent(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	syncPush(t, s, 0, Push{Shifts: []Change{
		{Date: "2026-11-03", Code: code("E"), EditedAt: 1}, // rev 1: marked
		{Date: "2026-11-20", Code: code("E"), EditedAt: 1}, // rev 2: outside the dates
		{Date: "2026-11-03", Code: code("L"), EditedAt: 2}, // rev 3: after the rev
	}})
	if err := s.MarkEmailed(ctx, "2026-11-02", "2026-11-08", 2, time.UnixMilli(9)); err != nil {
		t.Fatal(err)
	}
	got, err := s.UnsentChanges(ctx)
	if err != nil || len(got) != 2 || got[0].Rev != 2 || got[1].Rev != 3 {
		t.Errorf("unsent = %+v, %v; want revs 2 and 3", got, err)
	}
	// Marking is not a sync write: the phone pulls nothing for it.
	if pull := syncPush(t, s, 3, Push{}); pull.Rev != 3 || len(pull.ShiftChanges) != 0 {
		t.Errorf("pull after marking = %+v; want rev 3 and nothing new", pull)
	}
}

func TestMigration7LeavesNoHistoryToEmail(t *testing.T) {
	dir := t.TempDir()
	upTo6 := fstest.MapFS{}
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= "0007" {
			continue
		}
		body, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		upTo6[e.Name()] = &fstest.MapFile{Data: body}
	}
	s, err := open(dir, upTo6)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO shift_changes (rev, date, to_code, source, edited_at) VALUES (7, '2026-11-03', 'E', 'sheet', 1000)`); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, err := s.UnsentChanges(context.Background()); err != nil || len(got) != 0 {
		t.Errorf("unsent = %+v, %v; want none", got, err)
	}
	if pull := syncPush(t, s, 0, Push{}); len(pull.ShiftChanges) != 1 {
		t.Errorf("history = %+v; want the old change kept", pull.ShiftChanges)
	}
}
