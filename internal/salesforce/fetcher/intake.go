package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var intakeTable = "litify_pm__Intake__c"
var intakeFields = [...]string{
	"ID",
	"litify_pm__Client__c",
	"Name",
	"litify_pm__Matter__c",
	"Case_Type_text__c",
	"litify_pm__Status__c",
}

type Intake struct {
	SalesforceFetcher[sf.Intake]
	ctx   context.Context
	query string
}

func NewIntake(client salesforce.Client, ctx context.Context) Fetcher[sf.Intake] {
	return &Intake{
		SalesforceFetcher: SalesforceFetcher[sf.Intake]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE %%s", strings.Join(intakeFields[:], ","), intakeTable),
	}
}

func (m *Intake) Where(where string) ([]sf.Intake, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *Intake) ByRange(date1, date2 time.Time) ([]sf.Intake, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *Intake) ByIDs(ids []string) ([]sf.Intake, error) {
	if len(ids) == 0 {
		return []sf.Intake{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs("ID", ids))
	return m.Fetch(m.ctx, query)
}
