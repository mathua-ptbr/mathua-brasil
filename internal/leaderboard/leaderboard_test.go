package leaderboard

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/levels"
)

func TestComputeLevel(t *testing.T) {
	cases := []struct {
		mastered int
		expected string
	}{
		{0, "Iniciante"},
		{31, "Iniciante"},
		{32, "Aprendiz"},
		{64, "Estudante"},
		{96, "Estudioso"},
		{128, "Adepto"},
		{160, "Especialista"},
		{192, "Mestre"},
		{224, "Grão-Mestre"},
		{256, "Arquiteto da Matemática"},
		{284, "Arquiteto da Matemática"},
	}
	for _, tc := range cases {
		got := levels.Compute(tc.mastered)
		if got != tc.expected {
			t.Errorf("mastered=%d: expected %q, got %q", tc.mastered, tc.expected, got)
		}
	}
}
