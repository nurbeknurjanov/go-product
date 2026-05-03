package product

import (
	"context"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestValidateModel(t *testing.T) {
	//t.Helper()
	ctx := context.Background()
	testCases := []struct {
		name   string
		d      *domains.Product
		hasErr bool
	}{
		//{name: "empty data", d: nil, hasErr: true},
		{name: "empty data", d: &domains.Product{}, hasErr: true},
		{name: "empty string data", d: &domains.Product{Name: ""}, hasErr: true},
		{name: "valid data OK", d: &domains.Product{Name: "Alan"}, hasErr: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEntity(ctx, tc.d)
			assert.Equal(t, tc.hasErr, err != nil)
			if tc.hasErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
