package lister

import (
	"bytes"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/stretchr/testify/require"
)

func TestPrintTableWithDetails_WhenNoResources_PrintsPlainMessage(t *testing.T) {
	var buf bytes.Buffer
	ui.SetWriter(&buf)
	t.Cleanup(ui.RestoreWriter)

	printErr := printTableWithDetails(nil, nil)
	require.NoError(t, printErr)

	require.Equal(t, "No resources found\n", buf.String())
}

// Without a terminal the interactive table cannot open /dev/tty, so the rows
// are rendered once and printed. Before this fell back, any pipe, CI job or
// script listing a non-empty resource type failed with "could not open a new
// TTY" as soon as there was a row to draw.
func TestPrintTableWithDetails_WhenNotATerminal_PrintsRowsInsteadOfFailing(t *testing.T) {
	var buf bytes.Buffer
	ui.SetWriter(&buf)
	t.Cleanup(ui.RestoreWriter)

	isInteractive = func() bool { return false }
	t.Cleanup(func() { isInteractive = ui.IsInteractive })

	rs := []resources.ResourceData{
		{"id": "3MYZ9Yl1gHm2sUfbPH8KtIesEEX", "name": "google ads prod"},
	}

	require.NoError(t, printTableWithDetails(rs, nil))

	out := buf.String()
	require.Contains(t, out, "3MYZ9Yl1gHm2sUfbPH8KtIesEEX")
	require.Contains(t, out, "google ads prod")
	require.Contains(t, out, "ID")
}

func TestTableData_WhenRowsCarryKind_AddsKindColumn(t *testing.T) {
	columns, rows := tableData([]resources.ResourceData{{"id": "src-1", "name": "Users", "kind": "retl-source-table"}}, nil)

	require.Equal(t, "Kind", columns[len(columns)-1].Title)
	require.Equal(t, table.Row{"1", "src-1", "Users", "retl-source-table"}, rows[0])
}

func TestDetailValue_WhenNilPointer_IsEmpty(t *testing.T) {
	var createdAt *time.Time

	require.Equal(t, "", detailValue(createdAt))
}
