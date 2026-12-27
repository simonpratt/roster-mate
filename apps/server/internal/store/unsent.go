package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// UnsentChange is a shift change no email has covered yet (ADR 0006). Codes are "" for an
// unrostered date.
type UnsentChange struct {
	Rev        int64
	Date       string
	From       string // the code before this change
	Current    string // the date's code now, which a later change may have set
	Import     bool   // made by an import
	RecordedAt time.Time
}

// UnsentChanges returns every unsent shift change in rev order. It is one statement, so each
// Current reflects every change up to the last Rev returned and none after it.
func (s *Store) UnsentChanges(ctx context.Context) ([]UnsentChange, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.rev, c.date, c.from_code, s.code, c.source, c.recorded_at
		 FROM shift_changes c LEFT JOIN shifts s ON s.date = c.date
		 WHERE c.emailed_at IS NULL ORDER BY c.rev`)
	if err != nil {
		return nil, fmt.Errorf("read unsent changes: %w", err)
	}
	defer rows.Close()
	var changes []UnsentChange
	for rows.Next() {
		var c UnsentChange
		var from, current, source sql.NullString
		var recordedAt int64
		if err := rows.Scan(&c.Rev, &c.Date, &from, &current, &source, &recordedAt); err != nil {
			return nil, fmt.Errorf("read unsent changes: %w", err)
		}
		c.From, c.Current, c.Import = from.String, current.String, source.String == SourceImport
		c.RecordedAt = time.UnixMilli(recordedAt)
		changes = append(changes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read unsent changes: %w", err)
	}
	return changes, nil
}

// MarkEmailed marks the unsent changes dated first to last (inclusive) as handled at at, up to
// and including rev, so a change recorded after the email was built stays unsent.
func (s *Store) MarkEmailed(ctx context.Context, first, last string, rev int64, at time.Time) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE shift_changes SET emailed_at = ?
		 WHERE emailed_at IS NULL AND rev <= ? AND date BETWEEN ? AND ?`,
		at.UnixMilli(), rev, first, last); err != nil {
		return fmt.Errorf("mark changes emailed: %w", err)
	}
	return nil
}

// ExpireUnsent marks the unsent changes recorded before cutoff as handled at at.
func (s *Store) ExpireUnsent(ctx context.Context, cutoff, at time.Time) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE shift_changes SET emailed_at = ? WHERE emailed_at IS NULL AND recorded_at < ?`,
		at.UnixMilli(), cutoff.UnixMilli()); err != nil {
		return fmt.Errorf("expire unsent changes: %w", err)
	}
	return nil
}
