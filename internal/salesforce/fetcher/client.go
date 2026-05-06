package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var clientTable = "Account"
var clientFields = [...]string{
	"ID",
	"litify_pm__First_Name__c",
	"litify_pm__Last_Name__c",
	"Name",
}

type Client struct {
	SalesforceFetcher[sf.Client]
	ctx   context.Context
	query string
}

func NewClient(client salesforce.Client, ctx context.Context) Fetcher[sf.Client] {
	return &Client{
		SalesforceFetcher: SalesforceFetcher[sf.Client]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE %%s", strings.Join(clientFields[:], ","), clientTable),
	}
}

func (m *Client) Where(where string) ([]sf.Client, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *Client) ByRange(date1, date2 time.Time) ([]sf.Client, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *Client) ByIDs(ids []string) ([]sf.Client, error) {
	if len(ids) == 0 {
		return []sf.Client{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs("ID", ids))
	return m.Fetch(m.ctx, query)
}
