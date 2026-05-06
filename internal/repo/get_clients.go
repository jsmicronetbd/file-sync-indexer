package repo

import (
	"context"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"strings"
)

func formatIDs(IDs []string) string {
	return "{" + strings.Join(IDs, ",") + "}"
}

const clientsByIDsQuery = `
	SELECT id, name, first_name, last_name
	FROM clients
	WHERE id = ANY($1)
`

func (r *repo) ClientsByIDs(ctx context.Context, IDs []string) (res []dbmodels.Client, err error) {
	if len(IDs) == 0 {
		return
	}

	// Fetch.
	rows, err := r.db.Query(ctx, clientsByIDsQuery, formatIDs(IDs))
	if err != nil {

		return
	}
	defer rows.Close()

	// Read query results.
	for rows.Next() {
		var client dbmodels.Client
		if err = rows.Scan(&client.ID, &client.Name, &client.FirstName, &client.LastName); err != nil {
			return
		}
		res = append(res, client)
	}

	return
}
