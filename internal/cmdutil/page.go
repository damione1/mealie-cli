package cmdutil

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"

	"github.com/damione1/mealie-cli/internal/mealie"
)

// PageFlags are the pagination and ordering flags of list commands. Embed anonymously, call Fill on the generated
// params struct, then PrintPages.
type PageFlags struct {
	Page                *int    `name:"page" help:"Page number (starts at 1)."`
	PerPage             *int    `name:"per-page" help:"Items per page (-1 for all)."`
	OrderBy             *string `name:"order-by" placeholder:"FIELD" help:"Field to order by."`
	OrderDirection      *string `name:"order-direction" placeholder:"asc|desc" help:"Order direction: asc or desc."`
	OrderByNullPosition *string `name:"order-by-null-position" placeholder:"first|last" help:"Where nulls sort: first or last."`
	QueryFilter         *string `name:"query-filter" placeholder:"FILTER" help:"Mealie query filter expression."`
	PaginationSeed      *string `name:"pagination-seed" placeholder:"SEED" help:"Seed for random ordering."`
	All                 bool    `name:"all" help:"Fetch every page and print {\"total\": N, \"items\": [...]}."`
}

// Fill copies the set flags into a generated params struct (for example *mealie.GetAllApiOrganizersTagsGetParams)
// by field name. A set flag the operation does not support is a usage error.
func (p *PageFlags) Fill(params any) error {
	v := reflect.ValueOf(params)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return Internalf("PageFlags.Fill needs a pointer to a params struct, got %T", params)
	}
	v = v.Elem()
	set := func(field, flag string, ival *int, sval *string) error {
		if ival == nil && sval == nil {
			return nil
		}
		f := v.FieldByName(field)
		if !f.IsValid() || f.Kind() != reflect.Pointer {
			return Usagef("--%s is not supported by this command", flag)
		}
		nv := reflect.New(f.Type().Elem())
		switch nv.Elem().Kind() {
		case reflect.Int, reflect.Int32, reflect.Int64:
			if ival == nil {
				return Internalf("--%s: unexpected type %s", flag, f.Type())
			}
			nv.Elem().SetInt(int64(*ival))
		case reflect.String:
			if sval == nil {
				return Internalf("--%s: unexpected type %s", flag, f.Type())
			}
			nv.Elem().SetString(*sval)
		default:
			return Internalf("--%s: unexpected type %s", flag, f.Type())
		}
		f.Set(nv)
		return nil
	}
	for _, s := range []struct {
		field, flag string
		i           *int
		s           *string
	}{
		{"Page", "page", p.Page, nil},
		{"PerPage", "per-page", p.PerPage, nil},
		{"OrderBy", "order-by", nil, p.OrderBy},
		{"OrderDirection", "order-direction", nil, p.OrderDirection},
		{"OrderByNullPosition", "order-by-null-position", nil, p.OrderByNullPosition},
		{"QueryFilter", "query-filter", nil, p.QueryFilter},
		{"PaginationSeed", "pagination-seed", nil, p.PaginationSeed},
	} {
		if err := set(s.field, s.flag, s.i, s.s); err != nil {
			return err
		}
	}
	return nil
}

// Fetch performs one list request. Pass edit to the generated method as its request editor; PrintPages uses it to
// set page and perPage when --all is given.
type Fetch func(edit mealie.RequestEditorFn) (*http.Response, error)

// AllPages is the output of --all.
type AllPages struct {
	Total int               `json:"total"`
	Items []json.RawMessage `json:"items"`
}

const defaultAllPerPage = 100

// PrintPages prints one page, or every page when --all is set.
func (e *Env) PrintPages(p *PageFlags, fetch Fetch) error {
	noop := func(context.Context, *http.Request) error { return nil }
	if !p.All {
		return e.Print(fetch(noop))
	}
	perPage := defaultAllPerPage
	if p.PerPage != nil && *p.PerPage > 0 {
		perPage = *p.PerPage
	}
	out := AllPages{Items: []json.RawMessage{}}
	for page := 1; ; page++ {
		edit := func(_ context.Context, req *http.Request) error {
			q := req.URL.Query()
			q.Set("page", strconv.Itoa(page))
			q.Set("perPage", strconv.Itoa(perPage))
			req.URL.RawQuery = q.Encode()
			return nil
		}
		body, err := ReadJSON(fetch(edit))
		if err != nil {
			return err
		}
		var pg struct {
			Total      int               `json:"total"`
			TotalPages int               `json:"total_pages"`
			Items      []json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(body, &pg); err != nil {
			return Internalf("decoding page %d: %v", page, err)
		}
		out.Items = append(out.Items, pg.Items...)
		out.Total = pg.Total
		if len(pg.Items) == 0 || page >= pg.TotalPages {
			break
		}
	}
	if out.Total < len(out.Items) {
		out.Total = len(out.Items)
	}
	return e.PrintJSON(out)
}
