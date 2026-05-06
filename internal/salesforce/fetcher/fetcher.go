package fetcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/micronetbd/salesforce-golang"
	"net/url"
	"strings"
	"time"
)

type Fetcher[T any] interface {
	Where(where string) ([]T, error)
	ByRange(date1, date2 time.Time) ([]T, error)
	ByIDs(ids []string) ([]T, error)
}

func formatDate(date time.Time) string {
	return date.Format("2006-01-02T15:04:05.000Z")
}

func formatRange(date1, date2 time.Time) string {
	return fmt.Sprintf("LastModifiedDate >= %s AND LastModifiedDate < %s", formatDate(date1), formatDate(date2))
}

func formatIDs(field string, ids []string) string {
	return "(" + field + " = '" + strings.Join(ids, "' OR "+field+" = '") + "')"
}

type response[T any] struct {
	Data []T `json:"data"`
	Meta struct {
		Error *struct {
			Message string `json:"message"`
			Code    string `json:"code"`
		}
	} `json:"meta"`
}

type SalesforceFetcher[T any] struct {
	Client salesforce.Client
}

func (f *SalesforceFetcher[T]) Fetch(ctx context.Context, query string) ([]T, error) {
	path := fmt.Sprintf("/api/query?query=%s", url.QueryEscape(query))

	bytes, err := f.Client.Get(ctx, path)
	if err != nil {
		return []T{}, err
	}

	var res response[T]
	err = json.Unmarshal(bytes, &res)
	if err != nil {
		return []T{}, err
	}
	if res.Meta.Error != nil && res.Meta.Error.Message != "" {
		return []T{}, errors.New(res.Meta.Error.Message)
	}

	return res.Data, err
}
