package events

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/pagination"
)

func TestDisplayTimelineDatabaseBackupRestoreRequested(t *testing.T) {
	var event scalingo.Event
	err := json.Unmarshal([]byte(`{
   "type": "database_backup_restore_requested",
   "app_name": "sample-app",
   "user": {"username": "alice", "email": "alice@example.com"},
   "created_at": "2026-12-30T10:00:00Z",
   "type_data": {
     "addon_name": "PostgreSQL", "addon_uuid": "addon-123",
     "resource_id": "db-456", "backup_id": "backup-789",
     "remote_ip": "192.0.2.1"
   }
 }`), &event)
	require.NoError(t, err)

	for _, tc := range []struct {
		name           string
		displayAppName bool
	}{
		{"app timeline", false},
		{"user timeline", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output, err := os.CreateTemp(t.TempDir(), "timeline")
			require.NoError(t, err)
			stdout := os.Stdout
			os.Stdout = output
			defer func() { os.Stdout = stdout }()

			err = DisplayTimeline(scalingo.Events{event.Specialize()}, pagination.Meta{}, DisplayTimelineOpts{DisplayAppName: tc.displayAppName})
			require.NoError(t, output.Close())
			require.NoError(t, err)
			data, err := os.ReadFile(output.Name())
			require.NoError(t, err)
			line := string(data)
			require.Contains(t, line, "Database Backup Restore Requested")
			require.Contains(t, line, "Restore requested for PostgreSQL database db-456 using backup backup-789 from 192.0.2.1")
			require.Equal(t, 1, strings.Count(line, "alice@example.com"))
			require.Contains(t, line, "<alice (alice@example.com)>")
			require.Contains(t, line, "Dec 30 2026 10:00:00")
			require.Equal(t, tc.displayAppName, strings.Contains(line, "sample-app"))
		})
	}
}
