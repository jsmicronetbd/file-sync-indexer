package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var fileTable = "litify_docs__File_Info__c"
var fileFields = [...]string{
	"ID",
	"Name",
	"litify_docs__Folder_Path__c",
	"litify_docs__Related_To_Api_Name__c",
	"litify_docs__Related_To__c",
	"litify_docs__Version_Id__c",
	"litify_docs__File_Size__c",
	"LastModifiedDate",
}

type File struct {
	SalesforceFetcher[sf.File]
	ctx   context.Context
	query string
}

func NewFile(client salesforce.Client, ctx context.Context) Fetcher[sf.File] {
	return &File{
		SalesforceFetcher: SalesforceFetcher[sf.File]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE litify_docs__Delete__c != true AND %%s", strings.Join(fileFields[:], ","), fileTable),
	}
}

func (m *File) Where(where string) ([]sf.File, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *File) ByRange(date1, date2 time.Time) ([]sf.File, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *File) ByIDs(ids []string) ([]sf.File, error) {
	if len(ids) == 0 {
		return []sf.File{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs("ID", ids))
	return m.Fetch(m.ctx, query)
}
