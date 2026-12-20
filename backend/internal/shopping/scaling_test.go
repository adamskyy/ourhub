package shopping

import "testing"

func TestScaleQuantity(t *testing.T) {
	tests := []struct {
		name            string
		quantity        Quantity
		recipePortions  Portions
		plannedPortions Portions
		want            Quantity
	}{
		{
			name:            "scale down",
			quantity:        300_000,
			recipePortions:  400,
			plannedPortions: 200,
			want:            150_000,
		},
		{
			name:            "scale up",
			quantity:        300_0000,
			recipePortions:  400,
			plannedPortions: 600,
			want:            450_000,
		},
		{
			name:            "fractional planned portions",
			quantity:        300_000,
			recipePortions:  400,
			plannedPortions: 175,
			want:            131_250,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ScaleQuantity(tt.quantity, tt.recipePortions, tt.plannedPortions)
			if got != tt.want {
				t.Errorf("ScaleQuantity() = %v, want %v", got, tt.want)
			}
		})
	}
}
