package quantummechanics

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func TestPhysicsInvariants(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	defer router.Close()

	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 15; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, m := range requiredMeta {
					if strings.TrimSpace(p.Facts[m]) == "" {
						t.Fatalf("%s kp%d (%s): missing physics metadata %q", id, kp, p.Facts["kind"], m)
					}
				}
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d (%s): non-finite numeric answer %q", id, kp, p.Facts["kind"], p.Answer)
				}

				// Grader round-trip and tolerance.
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d (%s): numeric grader rejected own answer %q: %s", id, kp, p.Facts["kind"], p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d (%s): numeric grader accepted empty string", id, kp, p.Facts["kind"])
				}
				wrong := fmt.Sprintf("%.2f", av+13.75)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d (%s): numeric grader accepted wrong %q for %q", id, kp, p.Facts["kind"], wrong, p.Answer)
				}
				if strings.Contains(p.Answer, ".") {
					near := fmt.Sprintf("%.3f", av+0.002)
					if nr := router.Grade(grader.GradingNumeric, p.Answer, near); !nr.Correct {
						t.Fatalf("%s kp%d (%s): numeric grader rejected near %q for %q", id, kp, p.Facts["kind"], near, p.Answer)
					}
				}

				// Physical validity domain constraints by family.
				kind := p.Facts["kind"]
				inRange := func(lo, hi float64) {
					if av < lo-1e-9 || av > hi+1e-9 {
						t.Fatalf("%s kp%d (%s): answer %v outside [%v, %v]", id, kp, kind, av, lo, hi)
					}
				}
				switch kind {
				case "doppler_rel", "doppler_transverse":
					b := refFactsFloat(t, p.Facts, "beta")
					if b <= 0 || b >= 1 {
						t.Fatalf("%s (%s): relativistic beta=%v outside (0,1)", id, kind, b)
					}
				case "go_snell_critical":
					n1 := refFactsFloat(t, p.Facts, "n1")
					n2 := refFactsFloat(t, p.Facts, "n2")
					if n1 <= n2 {
						t.Fatalf("%s (%s): critical angle requires n1 > n2, got %v <= %v", id, kind, n1, n2)
					}
					inRange(0, 90)
				case "tf_phase_count":
					if av != 0 && av != 1 {
						t.Fatalf("%s (%s): phase parity must be 0 or 1, got %v", id, kind, av)
					}
				case "fd_single_intensity", "sp_prob_theta", "sg_tilt", "sg_cascade", "add_singlet_prob", "pn_mixing_prob", "fg_resonant_P", "fg_branching", "sm_unitarity", "sm_reflect_R":
					inRange(0, 100)
				case "step_R":
					inRange(0, 100)
					if refFactsFloat(t, p.Facts, "E_eV") <= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): above-step kinematics require E > V0", id, kind)
					}
				case "step_t_amp":
					if refFactsFloat(t, p.Facts, "E_eV") <= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): above-step kinematics require E > V0", id, kind)
					}
				case "bra_proj", "born_exponential_prob", "tdse_imag_decay", "coh_overlap", "sh_prob_l1", "iw_interval_prob", "delta_T", "dw_transfer_max", "ent_concurrence":
					inRange(0, 1)
				case "tise_match_r", "sp_rotation", "ent_singlet_corr":
					inRange(-1, 1)
				case "ent_chsh":
					inRange(-2*math.Sqrt2-0.01, 2*math.Sqrt2+0.01)
				case "fw_count":
					if av < 1 || av != math.Trunc(av) {
						t.Fatalf("%s (%s): bound-state count must be a positive integer, got %v", id, kind, av)
					}
				case "id_exchange_phase":
					if av != 1 && av != -1 {
						t.Fatalf("%s (%s): exchange phase must be +/-1, got %v", id, kind, av)
					}
				case "var_gaussian":
					if av < 0.5-0.011 {
						t.Fatalf("%s (%s): variational energy ratio %v below ground-state bound 1/2", id, kind, av)
					}
				case "wkb_gamow_exponent", "fg_rate", "pd_secular_split":
					if av <= 0 {
						t.Fatalf("%s (%s): expected positive quantity, got %v", id, kind, av)
					}
				case "wkb_amplitude_ratio":
					inRange(0.0001, 100)
				case "step_phase":
					if refFactsFloat(t, p.Facts, "E_eV") >= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): below-barrier kinematics require E < V0", id, kind)
					}
					inRange(-180, 0)
				case "fw_penetration":
					if refFactsFloat(t, p.Facts, "E_eV") >= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): below-barrier kinematics require E < V0", id, kind)
					}
				case "tun_exact_T":
					if refFactsFloat(t, p.Facts, "E_eV") >= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): below-barrier kinematics require E < V0", id, kind)
					}
					inRange(0, 100)
				case "tun_thick_ratio":
					if refFactsFloat(t, p.Facts, "E_eV") >= refFactsFloat(t, p.Facts, "V0_eV") {
						t.Fatalf("%s (%s): below-barrier kinematics require E < V0", id, kind)
					}
					inRange(0, 1)
				case "pn_second_order":
					if av > 0 {
						t.Fatalf("%s (%s): ground-state second-order shift must be nonpositive, got %v", id, kind, av)
					}
				case "eh_var_uniform", "herm_variance":
					if av < 0 {
						t.Fatalf("%s (%s): variance must be nonnegative, got %v", id, kind, av)
					}
				case "add_multiplets":
					if av < 1 || av != math.Trunc(av) {
						t.Fatalf("%s (%s): multiplet count must be positive integer, got %v", id, kind, av)
					}
				}
			}
		}
	}
}
