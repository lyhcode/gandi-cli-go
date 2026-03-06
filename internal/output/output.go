package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// Column defines a column for table or detail output.
type Column struct {
	Key   string
	Label string
}

func formatVal(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

// PrintTable renders a slice of maps as an ASCII table.
func PrintTable(data []map[string]any, columns []Column, title string) {
	if title != "" {
		fmt.Println(title)
	}

	table := tablewriter.NewWriter(os.Stdout)

	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = col.Label
	}
	table.SetHeader(headers)
	table.SetBorder(true)
	table.SetAutoWrapText(false)

	for _, row := range data {
		vals := make([]string, len(columns))
		for i, col := range columns {
			vals[i] = formatVal(row[col.Key])
		}
		table.Append(vals)
	}

	table.Render()
	fmt.Printf("Total: %d\n", len(data))
}

// PrintJSON outputs data as indented JSON to stdout.
func PrintJSON(data any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(data)
}

// PrintPlain outputs data in a simple key=value or line format.
func PrintPlain(data any) {
	switch v := data.(type) {
	case map[string]any:
		for k, val := range v {
			fmt.Printf("%s: %v\n", k, val)
		}
	case []map[string]any:
		for _, row := range v {
			parts := make([]string, 0, len(row))
			for k, val := range row {
				parts = append(parts, fmt.Sprintf("%s=%v", k, val))
			}
			fmt.Println(strings.Join(parts, " "))
		}
	default:
		fmt.Printf("%v\n", v)
	}
}

// PrintDetail renders a single item as a key-value list.
func PrintDetail(data map[string]any, fields []Column) {
	maxLen := 0
	for _, f := range fields {
		if len(f.Label) > maxLen {
			maxLen = len(f.Label)
		}
	}
	for _, f := range fields {
		val := data[f.Key]
		fmt.Printf("%-*s : %s\n", maxLen, f.Label, formatVal(val))
	}
}

// Output dispatches to the appropriate output function based on format.
func Output(data any, format string, columns []Column, detailFields []Column, title string) {
	switch format {
	case "json":
		PrintJSON(data)
	case "plain":
		switch v := data.(type) {
		case map[string]any:
			PrintPlain(v)
		default:
			PrintPlain(data)
		}
	default: // "table"
		switch v := data.(type) {
		case []map[string]any:
			PrintTable(v, columns, title)
		case map[string]any:
			if len(detailFields) > 0 {
				PrintDetail(v, detailFields)
			} else if len(columns) > 0 {
				PrintDetail(v, columns)
			} else {
				PrintPlain(v)
			}
		default:
			PrintPlain(data)
		}
	}
}
