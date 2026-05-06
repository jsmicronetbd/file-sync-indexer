package repo

import (
	"context"
)

const getVarQuery = `
	SELECT val FROM vars WHERE key = $1
`

func (r *repo) GetVar(ctx context.Context, key string) (string, error) {
	var val string
	err := r.db.QueryRow(ctx, getVarQuery, key).Scan(&val)
	return val, err
}
