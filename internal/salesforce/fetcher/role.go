package fetcher

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/salesforce-golang"
	"strings"
	"time"
)

var roleTable = "litify_pm__Role__c"

type Role[T any] struct {
	SalesforceFetcher[T]
	ctx                   context.Context
	conditionField, query string
}

func (m *Role[T]) ConditionField() string {
	return m.conditionField
}

func (m *Role[T]) Where(where string) ([]T, error) {
	query := fmt.Sprintf(m.query, where)
	return m.Fetch(m.ctx, query)
}

func (m *Role[T]) ByRange(date1, date2 time.Time) ([]T, error) {
	query := fmt.Sprintf(m.query, formatRange(date1, date2))
	return m.Fetch(m.ctx, query)
}

func (m *Role[T]) ByIDs(ids []string) ([]T, error) {
	if len(ids) == 0 {
		return []T{}, nil
	}
	query := fmt.Sprintf(m.query, formatIDs(m.ConditionField(), ids))
	return m.Fetch(m.ctx, query)
}

type MatterRole struct {
	Role[sf.MatterRole]
}

var matterRoleFields = [...]string{
	"litify_pm__Party__c",
	"litify_pm__Matter__c",
}

func NewMatterRole(client salesforce.Client, ctx context.Context) Fetcher[sf.MatterRole] {
	return &Role[sf.MatterRole]{
		SalesforceFetcher: SalesforceFetcher[sf.MatterRole]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE (litify_pm__Role__c = 'Patient' OR litify_pm__Role__c = 'Plaintiff') AND %%s", strings.Join(matterRoleFields[:], ","), roleTable),
		conditionField:    "litify_pm__Matter__c",
	}
}

type IntakeRole struct {
	Role[sf.IntakeRole]
}

var intakeRoleFields = [...]string{
	"litify_pm__Party__c",
	"litify_pm__Intake__c",
}

func NewIntakeRole(client salesforce.Client, ctx context.Context) Fetcher[sf.IntakeRole] {
	return &Role[sf.IntakeRole]{
		SalesforceFetcher: SalesforceFetcher[sf.IntakeRole]{client},
		ctx:               ctx,
		query:             fmt.Sprintf("SELECT %s FROM %s WHERE (litify_pm__Role__c = 'Patient' OR litify_pm__Role__c = 'Plaintiff') AND %%s", strings.Join(intakeRoleFields[:], ","), roleTable),
		conditionField:    "litify_pm__Intake__c",
	}
}
