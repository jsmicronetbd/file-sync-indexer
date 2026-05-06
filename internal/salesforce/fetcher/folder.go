package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var folderTable = "litify_docs__Folder_Structure_Assignment__c"
var folderFields = [...]string{
	"ID",
	"litify_docs__Folder_Structure__c",
	"litify_docs__Record_Id__c",
}

type Folder struct {
	SalesforceFetcher[sf.Folder]
	ctx   context.Context
	query string
}

func NewFolder(client salesforce.Client, ctx context.Context) Fetcher[sf.Folder] {
	return &Folder{
		SalesforceFetcher: SalesforceFetcher[sf.Folder]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE litify_docs__Record_Id__c != null AND %%s", strings.Join(folderFields[:], ","), folderTable),
	}
}

func (m *Folder) Where(where string) ([]sf.Folder, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *Folder) ByRange(date1, date2 time.Time) ([]sf.Folder, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *Folder) ByIDs(ids []string) ([]sf.Folder, error) {
	if len(ids) == 0 {
		return []sf.Folder{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs("ID", ids))
	return m.Fetch(m.ctx, query)
}
