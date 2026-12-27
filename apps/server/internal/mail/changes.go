package mail

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/simonpratt/roster-mate/apps/server/internal/store"
)

// ChangedShift is a date whose code ended up different. "" is unrostered.
type ChangedShift struct{ Date, From, To string }

// ChangesEmail is the view the roster changes email's templates fill, precomputed as RosterEmail is.
type ChangesEmail struct {
	Subject   string // "Roster changes: 3 Nov – 9 Nov"
	Preheader string // hidden preview text, "Tue 3 Nov: Early → Late"
	Heading   string // "2 shifts changed"
	Rows      []ChangeRow
}

// ChangeRow is one changed date.
type ChangeRow struct {
	Date    string // "Tue 3 Nov"
	RowLine string

	FromCode, FromBg, FromFg, FromLine string
	ToCode, ToBg, ToFg, ToLine         string

	Label string // "Early → Late"
}

// netChanges reduces changes (in rev order) to one per date, in date order: from before its first
// change to the code it has now. Dates before today, and dates back where they started, are left out.
func netChanges(changes []store.UnsentChange, today string) []ChangedShift {
	seen := map[string]bool{}
	var net []ChangedShift
	for _, c := range changes {
		if seen[c.Date] {
			continue
		}
		seen[c.Date] = true
		if c.Date >= today && c.From != c.Current {
			net = append(net, ChangedShift{Date: c.Date, From: c.From, To: c.Current})
		}
	}
	sort.Slice(net, func(i, j int) bool { return net[i].Date < net[j].Date })
	return net
}

// BuildChangesEmail builds the view for changes, at least one, in date order. today decides
// whether the subject names the year.
func BuildChangesEmail(changes []ChangedShift, today time.Time) ChangesEmail {
	var e ChangesEmail
	var first, last time.Time
	var preview []string
	for i, c := range changes {
		d, err := time.Parse(dateLayout, c.Date)
		if err != nil {
			continue // sync only stores valid dates
		}
		if first.IsZero() {
			first = d
		}
		last = d
		row := ChangeRow{Date: longDate(d), RowLine: rowLine}
		if i == 0 {
			row.RowLine = "0"
		}
		fromCode, fromLabel, from := display(c.From)
		toCode, toLabel, to := display(c.To)
		row.FromCode, row.FromBg, row.FromFg, row.FromLine = fromCode, from.bg, from.fg, from.line
		row.ToCode, row.ToBg, row.ToFg, row.ToLine = toCode, to.bg, to.fg, to.line
		row.Label = fromLabel + " → " + toLabel
		e.Rows = append(e.Rows, row)
		if i < 3 { // as much as an inbox shows
			preview = append(preview, row.Date+": "+row.Label)
		}
	}
	e.Subject = "Roster changes: " + shortRange(first, last, today)
	e.Preheader = strings.Join(preview, ", ")
	e.Heading = "1 shift changed"
	if len(e.Rows) != 1 {
		e.Heading = fmt.Sprintf("%d shifts changed", len(e.Rows))
	}
	return e
}
