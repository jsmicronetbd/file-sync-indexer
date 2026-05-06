package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var matterTable = "litify_pm__Matter__c"
var matterFields = [...]string{
	"ID",
	"litify_pm__Client__c",
	"Name",
	"litify_pm__Primary_Intake__c",
	"Case_Type_Name__c",
	"litify_pm__Status__c",
}

type Matter struct {
	SalesforceFetcher[sf.Matter]
	ctx   context.Context
	query string
}

func NewMatter(client salesforce.Client, ctx context.Context) Fetcher[sf.Matter] {
	return &Matter{
		SalesforceFetcher: SalesforceFetcher[sf.Matter]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE %%s", strings.Join(matterFields[:], ","), matterTable),
	}
}

func (m *Matter) Where(where string) ([]sf.Matter, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *Matter) ByRange(date1, date2 time.Time) ([]sf.Matter, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *Matter) ByIDs(ids []string) ([]sf.Matter, error) {
	if len(ids) == 0 {
		return []sf.Matter{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs("ID", ids))
	return m.Fetch(m.ctx, query)
}
