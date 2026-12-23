package lister

import (
	"bytes"
	"testing"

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

func TestTableData_WhenARowIsSkipped_AddsTheReason(t *testing.T) {
	columns, rows := tableData([]resources.ResourceData{
		{"id": "conn-1", "name": "a"},
		{"id": "conn-2", "name": "b", "skipped": "destination \"dst-gone\" was not found in this workspace"},
	}, nil)

	require.Equal(t, table.Column{Title: "Skipped", Width: 54}, columns[len(columns)-1])
	require.Equal(t, []table.Row{
		{"1", "conn-1", "a", "-"},
		{"2", "conn-2", "b", `destination "dst-gone" was not found in this workspace`},
	}, rows)
}
