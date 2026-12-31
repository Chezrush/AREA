package audit

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"uuid"
)

// ExportOperation is the operation recorded for an export of the log.
const ExportOperation = "audit.export"

// exportBatch is how many entries are held in memory at once.
const exportBatch = 500

var exportColumns = []string{
	"id", "occurred_at", "actor_id", "subject_id", "assisted_session_id",
	"operation", "target", "outcome", "request_id", "approver_id", "reason",
}

// Export writes the entries of filter to w as CSV, the most recent first, a batch at a time.
//
// The export is recorded first, with actor and requestID, and nothing is written to w when it
// cannot be: its "succeeded" means authorized and started, not delivered in full. Its own entry is not part of the file. An error afterwards leaves a truncated file,
// which the caller must not present as complete.
func (l *Log) Export(ctx context.Context, actor uuid.UUID, requestID string, filter Filter, w io.Writer) error {
	// An end in the future would let the file contain the entry of its own export.
	if now := l.now(); filter.Until.IsZero() || filter.Until.After(now) {
		filter.Until = now
	}
	q, err := l.query(filter)
	if err != nil {
		return err
	}
	q.Limit = exportBatch
	if _, err := l.Record(ctx, Entry{Actor: actor, Operation: ExportOperation, Outcome: Succeeded, RequestID: requestID}); err != nil {
		return err
	}
	out := csv.NewWriter(w)
	if err := out.Write(exportColumns); err != nil {
		return fmt.Errorf("audit: export: %w", err)
	}
	for {
		entries, err := l.store.AuditEntries(ctx, q)
		if err != nil {
			return fmt.Errorf("audit: export: %w", err)
		}
		for _, e := range entries {
			if err := out.Write(record(e)); err != nil {
				return fmt.Errorf("audit: export: %w", err)
			}
		}
		out.Flush()
		if err := out.Error(); err != nil {
			return fmt.Errorf("audit: export: %w", err)
		}
		if len(entries) < exportBatch {
			return nil
		}
		last := entries[len(entries)-1]
		q.BeforeTime, q.BeforeID = last.OccurredAt, last.ID
	}
}

func record(e Entry) []string {
	optional := func(id uuid.UUID) string {
		if id == uuid.Nil() {
			return ""
		}
		return id.String()
	}
	return []string{
		e.ID.String(), e.OccurredAt.UTC().Format(time.RFC3339Nano), optional(e.Actor), optional(e.Subject),
		optional(e.AssistedSession), e.Operation, cell(e.Target), string(e.Outcome), cell(e.RequestID),
		optional(e.Approver), cell(e.Reason),
	}
}

// formulaStart finds what a spreadsheet would read as the start of a formula: at the start of the
// value, or after a character on which it may split the value into cells (";" in a French locale,
// a tab, a new line). Spaces and quotes may come in between.
var formulaStart = regexp.MustCompile(`(^|[;\t\r\n])([ "']*)([=+\-@])`)

// cell keeps a spreadsheet from running a value as a formula (CSV injection).
func cell(value string) string {
	value = formulaStart.ReplaceAllString(value, "$1$2'$3")
	if value != "" && strings.ContainsRune("\t\r\n", rune(value[0])) {
		return "'" + value
	}
	return value
}
