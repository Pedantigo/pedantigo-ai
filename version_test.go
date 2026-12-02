package pai

import (
	"testing"

	"github.com/Pedantigo/pedantigo/v2/validator"
	"github.com/stretchr/testify/require"
)

func TestVersion_ReturnsDesignPhasePlaceholder(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "design-phase build - returns dev placeholder", want: "0.0.0-dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, Version())
		})
	}
}

// TestDependencyWiring_PedantigoValidator proves the pedantigo v2 validator
// dependency resolves and round-trips JSON, so later phases can build the
// agent runtime on top of it.
func TestDependencyWiring_PedantigoValidator(t *testing.T) {
	type payload struct {
		Name string `json:"name" validate:"required"`
	}
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid payload - unmarshals and validates", input: `{"name":"ok"}`, want: "ok", wantErr: false},
		{name: "missing required key - returns error", input: `{}`, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validator.Unmarshal[payload]([]byte(tt.input))
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got.Name)
		})
	}
}
