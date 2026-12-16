package rest

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/require"
)

type computedOrderModel struct {
	schema.BaseSchema
	ID         int64 `json:"id"`
	TotalCents int64 `json:"total_cents"`
	FailCtx    bool  `json:"fail_ctx"`
}

func (m *computedOrderModel) FormattedTotal() string {
	return fmt.Sprintf("$%.2f", float64(m.TotalCents)/100)
}

func (m *computedOrderModel) CtxSummary(ctx context.Context) (string, error) {
	if m.FailCtx {
		return "", errors.New("computed failure")
	}
	return fmt.Sprintf("order-%d", m.ID), nil
}

type computedListAdminMock struct {
	core.AdminInterface
	meta *core.Metadata
}

func (s *computedListAdminMock) GetMetadata(context.Context, any) (*core.Metadata, error) {
	return s.meta, nil
}

func (s *computedListAdminMock) ModelType() reflect.Type {
	return reflect.TypeOf(computedOrderModel{})
}

func TestFilterAdminListEvaluatesComputedListDisplayColumns(t *testing.T) {
	meta := &core.Metadata{
		Name:        "orders",
		ListDisplay: []string{"id", "FormattedTotal", "CtxSummary"},
		Fields: []core.FieldMetadata{
			{Name: "id", Type: "int64"},
			{Name: "total_cents", Type: "int64"},
		},
	}
	adm := &computedListAdminMock{meta: meta}

	resp := &core.PaginatedResponse{
		Results: []*computedOrderModel{
			{ID: 7, TotalCents: 4999},
		},
	}

	require.NoError(t, filterAdminList(context.Background(), adm, nil, resp))
	rows, ok := resp.Results.([]any)
	require.True(t, ok)
	require.Len(t, rows, 1)

	row, ok := rows[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "$49.99", row["FormattedTotal"])
	require.Equal(t, "order-7", row["CtxSummary"])
}

func TestFilterAdminListPropagatesComputedColumnError(t *testing.T) {
	meta := &core.Metadata{
		Name:        "orders",
		ListDisplay: []string{"id", "CtxSummary"},
		Fields: []core.FieldMetadata{
			{Name: "id", Type: "int64"},
		},
	}
	adm := &computedListAdminMock{meta: meta}
	resp := &core.PaginatedResponse{
		Results: []*computedOrderModel{
			{ID: 8, FailCtx: true},
		},
	}

	err := filterAdminList(context.Background(), adm, nil, resp)
	require.EqualError(t, err, "computed failure")
}
