# Shift changes are the queue for roster changes emails

Recipients should hear about shifts changed after a roster email, without one email per edit. The
server already records every shift change (ADR 0004), so that table is also the queue: each row
gains `recorded_at`, the server's time when it applied the edit, and `emailed_at`, null until an
email has covered the change or it needs none. Every 10 minutes a ticker in the server process
sends one roster changes email for the unsent rows, but only once the newest is at least 5 minutes
old, so a run of edits is not split.

A roster email marks every unsent change in the weeks it covered, whatever its source, because it
shows the current code of each of those dates. Import changes still unsent when the ticker runs
mean the roster email was lost or reached nobody, so the ticker sends the roster email again. This
means a roster email is no longer lost when the server stops during its delay (ADR 0005).

## Considered Options

- **Marking import changes as sent when they are recorded**: simpler, but a lost roster email could
  never be noticed, and earlier edits in the same weeks would be emailed twice.
- **A single "emailed up to this rev" watermark**: no new column per row, but a roster email covers
  some dates and not others, which one number can't express.
- **Ageing changes by `edited_at`**: already stored, but it is the phone's clock, and an edit made
  offline would look old the moment it synced.
- **A separate cron job**: a second process on the same SQLite file, for no gain over a ticker.

## Consequences

- An email that reaches no recipient is retried at each tick; one that reaches some is not, so a
  failed recipient misses it rather than the others getting it twice.
- A crash between sending and marking sends the email twice.
- Changes unsent after 24 hours are dropped, so turning email on later doesn't send a backlog.
- Neither column syncs, and marking a change does not bump its `rev`.
