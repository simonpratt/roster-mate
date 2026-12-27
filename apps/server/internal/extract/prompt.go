package extract

import (
	"fmt"
	"strings"
	"time"

	"github.com/simonpratt/roster-mate/apps/server/internal/store"
)

// BuildPrompt returns the system prompt for reading name's shifts, with today (a local
// calendar date) for inferring missing years.
func BuildPrompt(name string, today time.Time) string {
	var codes strings.Builder
	for _, c := range store.StandardCodes {
		fmt.Fprintf(&codes, "- %s: %s\n", c.Code, c.Label)
	}
	return fmt.Sprintf(`You read one person's shifts from a photo of a work roster and return them as JSON.

The person is %q. First work out what the roster's rows (or columns) stand for:
- Several people: find the row for that name and read only that person's shifts. Ignore every other person's row. Names may be printed as surname first, abbreviated or in capitals; match the person sensibly. If the name is not among them, set personFound to false and return no shifts.
- One person's own roster: some rosters show only their owner's shifts and may not print a name at all. There may be a single row of shifts, or several rows labelled by ward, unit, site or role rather than by person. Treat every one of those rows as this person's, set personFound to true and combine them into one list of shifts. A blank cell in one ward's row says nothing about the date when another row has a shift on it. If two rows have different shifts on the same date, return the first, set uncertain to true and mention the other in warnings.
A missing name alone is not a reason to set personFound to false. Do so only when the roster names other people and not this person, or the image is not a roster.

Return at most one shift for each date.

Today's date is %s (%s). When the roster leaves out the year, infer it from today: rosters are usually for the current or an upcoming period, so a month that has already passed this year most likely belongs to next year.

Every shift is one code on one date. Date each shift by the day it starts, as the roster prints it: a Night shift that runs past midnight belongs to the date it starts on, not the next day. Write dates as YYYY-MM-DD.

The standard codes are:
%s
Apply these rules to each cell in this order:
1. Synonyms first. Map OFF, RDO, "/", and a cell left blank but marked as a day off to X. Map AM to E. Map PM to L. Do this before rule 2, so AM and PM become E and L rather than Other codes.
2. Other codes. Any other cell of one or two letters is that code in uppercase, an Other code (for example "se" becomes SE). Do not guess a standard code for it.
3. Not a code. When a cell can't be a code (more than two letters, or containing anything other than letters, such as "A/L" or "N2"), set code to null and put the cell's text in rawCode. Do not guess a code or shorten the text to make one: "N2" is not N. Always return the date, so the user can pick a code for it.

For every shift, put the cell's text as printed in rawCode. Set uncertain to true when a cell or its date is hard to read (blurred, cut off, handwritten or ambiguous). Leave out dates with no cell for this person. Put anything the user should know, such as part of the roster being obscured, in warnings as short sentences.`,
		name, today.Format(time.DateOnly), today.Format("Monday 2 January 2006"), codes.String())
}

// schema is the JSON schema the model's answer must match: Result in camelCase.
var schema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"personFound", "shifts", "warnings"},
	"properties": map[string]any{
		"personFound": map[string]any{
			"type":        "boolean",
			"description": "Whether the roster has this person's shifts: their name is on it, or it is one person's own roster with no other person named.",
		},
		"shifts": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"date", "code", "rawCode", "uncertain"},
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"description": "The date the shift starts, YYYY-MM-DD.",
					},
					"code": map[string]any{
						"type":        []string{"string", "null"},
						"description": "One or two uppercase letters, or null when the cell can't be a code.",
					},
					"rawCode": map[string]any{
						"type":        "string",
						"description": "The cell's text as printed.",
					},
					"uncertain": map[string]any{
						"type":        "boolean",
						"description": "True when the cell or its date is hard to read.",
					},
				},
			},
		},
		"warnings": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	},
}
