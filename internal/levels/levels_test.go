package levels

import (
	"testing"
)

func TestComputeTiers(t *testing.T) {
	cases := []struct {
		mastered int
		want     string
	}{
		{-10, "Iniciante"},
		{-1, "Iniciante"},
		{0, "Iniciante"},
		{1, "Iniciante"},
		{31, "Iniciante"},
		{32, "Aprendiz"},
		{33, "Aprendiz"},
		{63, "Aprendiz"},
		{64, "Estudante"},
		{95, "Estudante"},
		{96, "Estudioso"},
		{127, "Estudioso"},
		{128, "Adepto"},
		{159, "Adepto"},
		{160, "Especialista"},
		{191, "Especialista"},
		{192, "Mestre"},
		{223, "Mestre"},
		{224, "Grão-Mestre"},
		{255, "Grão-Mestre"},
		{256, "Arquiteto da Matemática"},
		{300, "Arquiteto da Matemática"},
		{1250, "Arquiteto da Matemática"},
	}
	for _, tc := range cases {
		if got := Compute(tc.mastered); got != tc.want {
			t.Errorf("Compute(%d) = %q, want %q", tc.mastered, got, tc.want)
		}
	}
}

func TestAllTiersSortedAndNonEmpty(t *testing.T) {
	if len(All) == 0 {
		t.Fatal("levels.All must not be empty")
	}
	prevMin := -1
	for i, l := range All {
		if l.Title == "" {
			t.Errorf("level %d has empty title", i)
		}
		if l.Min <= prevMin {
			t.Errorf("level %d Min (%d) must be strictly greater than previous (%d)", i, l.Min, prevMin)
		}
		prevMin = l.Min
	}
}
