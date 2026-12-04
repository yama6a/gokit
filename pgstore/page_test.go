package pgstore_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yama6a/gokit/v2/pgstore"
)

func TestList(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	insertItems(t, db, "a", "b", "c", "d", "e")
	items := []item{{1, "a"}, {2, "b"}, {3, "c"}, {4, "d"}, {5, "e"}}

	tests := []struct {
		name string
		page pgstore.Page
		want []item
	}{
		{name: "limit 0 returns every row", page: pgstore.Page{}, want: items},
		{name: "first page", page: pgstore.Page{Limit: 2}, want: items[:2]},
		{name: "offset without limit", page: pgstore.Page{Offset: 3}, want: items[3:]},
		{name: "last page is short", page: pgstore.Page{Offset: 4, Limit: 2}, want: items[4:]},
		{name: "past the end", page: pgstore.Page{Offset: 5, Limit: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := pgstore.List(t.Context(), db, tt.page, scanItem, `SELECT id, name FROM items ORDER BY id`)
			require.NoError(t, err)
			require.Equal(t, pgstore.Result[item]{Items: tt.want, Total: 5}, got)
		})
	}
}

func TestList_PassesArgs(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	insertItems(t, db, "a", "b", "c")

	got, err := pgstore.List(t.Context(), db, pgstore.Page{Limit: 1}, scanItem,
		`SELECT id, name FROM items WHERE id > $1 ORDER BY id`, 1)
	require.NoError(t, err)
	require.Equal(t, pgstore.Result[item]{Items: []item{{2, "b"}}, Total: 2}, got)
}
