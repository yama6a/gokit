package pgstoretest

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestMigrationsKey_ChangesWithFiles(t *testing.T) {
	t.Parallel()

	base := fstest.MapFS{"migrations/001.sql": {Data: []byte("a")}}
	tests := []struct {
		name string
		fsys fstest.MapFS
		same bool
	}{
		{name: "same files", fsys: fstest.MapFS{"migrations/001.sql": {Data: []byte("a")}}, same: true},
		{name: "file outside migrations", fsys: fstest.MapFS{"migrations/001.sql": {Data: []byte("a")}, "x.sql": {}}, same: true},
		{name: "changed body", fsys: fstest.MapFS{"migrations/001.sql": {Data: []byte("b")}}},
		{name: "renamed file", fsys: fstest.MapFS{"migrations/002.sql": {Data: []byte("a")}}},
		{name: "added file", fsys: fstest.MapFS{"migrations/001.sql": {Data: []byte("a")}, "migrations/002.sql": {}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.same, migrationsKey(t, base) == migrationsKey(t, tt.fsys))
		})
	}
}
