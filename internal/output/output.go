// Package output renders CLI results either as aligned text tables or as
// JSON, selected by the global --json flag.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

// Printer renders values as either JSON or a table, depending on the
// caller's --json setting.
type Printer struct {
	JSON bool
	Out  io.Writer
}

func New(jsonMode bool) *Printer {
	return &Printer{JSON: jsonMode, Out: os.Stdout}
}

// JSON prints v as indented JSON, regardless of p.JSON - used for commands
// with no meaningful table form (e.g. printing a single scalar).
func (p *Printer) JSONValue(v any) error {
	enc := json.NewEncoder(p.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Table prints headers/rows as a table, or as JSON (an array of the given
// rowsAsJSON value) if p.JSON is set. Callers pass both a flattened
// header/rows pair (for table mode) and the original structured value (for
// JSON mode) so JSON output isn't lossy compared to what the API returned.
func (p *Printer) Table(headers []string, rows [][]string, rowsAsJSON any) error {
	if p.JSON {
		return p.JSONValue(rowsAsJSON)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(p.Out, "(none)")
		return err
	}
	tw := tabwriter.NewWriter(p.Out, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, joinTab(headers)); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(tw, joinTab(row)); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func joinTab(fields []string) string {
	s := ""
	for i, f := range fields {
		if i > 0 {
			s += "\t"
		}
		s += f
	}
	return s
}

// Line prints a plain message, or a {"message": ...} JSON object.
func (p *Printer) Line(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if p.JSON {
		_ = p.JSONValue(map[string]string{"message": msg})
		return
	}
	_, _ = fmt.Fprintln(p.Out, msg)
}

// Value prints v as JSON if p.JSON, otherwise via the given plain-text
// renderer function (typically a series of fmt.Fprintf calls to p.Out).
func (p *Printer) Value(v any, render func()) error {
	if p.JSON {
		return p.JSONValue(v)
	}
	render()
	return nil
}
