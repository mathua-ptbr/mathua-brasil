package operationsresearch

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/latexnorm"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/latex"
	"github.com/chuma-beep/mathua/internal/quality"
)

var waveIDs = []string{
	"or.net.min_cost_flow",
	"or.net.network_simplex",
	"or.net.transportation_assign",
	"or.net.multicommodity",
	"or.net.cpm_scheduling",
	"or.net.pert_uncertainty",
	"or.net.time_cost_crashing",
	"or.net.facility_location",
	"or.net.tsp_vrp",
	"or.net.steiner_network_design",
	"or.inv.eoq",
	"or.inv.eoq_discounts",
	"or.inv.wagner_whitin",
	"or.inv.newsvendor",
	"or.inv.base_stock",
	"or.inv.s_s_policy",
	"or.inv.qr_safety_stock",
	"or.inv.risk_pooling",
	"or.inv.multi_echelon",
	"or.inv.bullwhip",
	"or.q.kendall_little",
	"or.q.mm1",
	"or.q.mmc",
	"or.q.finite_erlang_b",
	"or.q.mg1_pk",
	"or.q.priority_queues",
	"or.q.burke_tandem",
	"or.q.jackson_open",
	"or.q.closed_gordon_newell",
	"or.q.kingman_heavy_traffic",
	"or.mdp.finite_dp",
	"or.mdp.discounted_mdp",
	"or.mdp.value_iteration",
	"or.mdp.policy_iteration",
	"or.mdp.lp_mdp",
	"or.mdp.average_reward",
	"or.mdp.optimal_stopping",
	"or.mdp.multi_armed_bandits",
	"or.mdp.gittins_ucb",
	"or.mdp.approximate_dp",
	"or.rel.coherent_systems",
	"or.rel.k_out_of_n",
	"or.rel.birnbaum_importance",
	"or.rel.renewal_reward",
	"or.rel.block_maintenance",
	"or.rel.des_architecture",
	"or.rel.inverse_transform",
	"or.rel.crn_antithetic",
	"or.rel.control_stratified",
	"or.rel.steady_state_sim",
}

func refRound(x float64, places int) float64 {
	scale := math.Pow10(places)
	r := math.Round(x*scale) / scale
	if r == 0 {
		return 0
	}
	return r
}

func refFmt(x float64, places int) string {
	return fmt.Sprintf("%.*f", places, refRound(x, places))
}

func refChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func testFactInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad int fact %s=%q: %v", key, raw, err)
	}
	return v
}

// recomputeIndependent recomputes every one of the 150 families from Facts
// alone, without calling any helper in the generator package.
func recomputeIndependent(t *testing.T, facts map[string]string) string {
	t.Helper()
	g := func(k string) int { return testFactInt(t, facts, k) }
	gf := func(k string) float64 { return float64(g(k)) }
	kind := facts["kind"]
	switch kind {
	// Network flows
	case "mcf_parallel_arc_cost":
		F, uA, cA, cB := g("F"), g("uA"), g("cA"), g("cB")
		if F <= uA {
			return strconv.Itoa(F * cA)
		}
		return strconv.Itoa(uA*cA + (F-uA)*cB)
	case "mcf_reduced_cost":
		return strconv.Itoa(g("c") + g("piU") - g("piV"))
	case "mcf_node_supply":
		return strconv.Itoa(g("outflow") + g("demand") - g("inflow"))
	case "nsimplex_nonbasic_lower":
		return strconv.Itoa(g("m") - (g("n") - 1) - g("k"))
	case "nsimplex_pivot_delta":
		return strconv.Itoa(g("theta") * (g("cEnter") - g("cLeave")))
	case "nsimplex_tree_path_cost":
		return strconv.Itoa(g("F") * (g("c1") + g("c2") + g("c3")))
	case "transport_basic_cells":
		return strconv.Itoa(g("m") + g("n") - 1)
	case "assign_injections":
		out := 1
		for i := 0; i < g("k"); i++ {
			out *= g("n") - i
		}
		return strconv.Itoa(out)
	case "transport_dummy_demand":
		return strconv.Itoa(g("s1") + g("s2") - g("d"))
	case "mcf_shared_arc_cap":
		return strconv.Itoa(min(g("d1")+g("d2"), g("C")))
	case "mcf_commodity_balance":
		return strconv.Itoa(g("inflow") + g("supply") - g("demand"))
	case "mcf_two_commodity_cost":
		return strconv.Itoa(g("d1")*g("c1") + g("d2")*g("c2"))
	case "cpm_parallel_makespan":
		return strconv.Itoa(max(g("a")+g("b"), g("c")+g("d")))
	case "cpm_activity_slack":
		return strconv.Itoa(g("LF") - g("d") - g("ES"))
	case "cpm_short_path_slack":
		return strconv.Itoa(max(g("a")+g("b"), g("c")) - g("c"))
	case "pert_expected_time":
		return refFmt((gf("a")+4*gf("m")+gf("b"))/6.0, 2)
	case "pert_path_variance":
		v1 := (gf("b1") - gf("a1")) / 6.0
		v2 := (gf("b2") - gf("a2")) / 6.0
		return refFmt(v1*v1+v2*v2, 4)
	case "pert_z_score":
		mean := (gf("a") + 4*gf("m") + gf("b")) / 6.0
		sd := (gf("b") - gf("a")) / 6.0
		return refFmt((gf("T")-mean)/sd, 2)
	case "crash_linear_cost":
		return strconv.Itoa(g("normalCost") + g("c")*g("x"))
	case "crash_slope":
		return strconv.Itoa((g("cc") - g("nc")) / (g("nt") - g("ct")))
	case "crash_greedy_min_cost":
		type pair struct{ cost, cap int }
		arr := []pair{{g("c1"), g("a1")}, {g("c2"), g("a2")}, {g("c3"), g("a3")}}
		for i := 0; i < len(arr); i++ {
			for j := i + 1; j < len(arr); j++ {
				if arr[j].cost < arr[i].cost {
					arr[i], arr[j] = arr[j], arr[i]
				}
			}
		}
		rem := g("r")
		total := 0
		for _, a := range arr {
			if rem == 0 {
				break
			}
			take := a.cap
			if take > rem {
				take = rem
			}
			total += take * a.cost
			rem -= take
		}
		return strconv.Itoa(total)
	case "facloc_ucfl_cost":
		return strconv.Itoa(g("k")*g("f") + g("d")*g("c"))
	case "facloc_capacitated_cost":
		need := (g("d") + g("cap") - 1) / g("cap")
		return strconv.Itoa(need * g("f"))
	case "facloc_two_site_choice":
		d := g("d")
		return strconv.Itoa(min(g("fA")+g("cA")*d, g("fB")+g("cB")*d))
	case "vrp_subset_choices":
		return strconv.Itoa(refChoose(g("n"), g("k")))
	case "vrp_subtour_constraints":
		n := g("n")
		return strconv.Itoa(refPow(2, n-1) - n - 1)
	case "vrp_min_vehicles":
		sum := g("d1") + g("d2") + g("d3")
		return strconv.Itoa((sum + g("Q") - 1) / g("Q"))
	case "steiner_fixed_charge_cost":
		return strconv.Itoa(g("f1") + g("f2") + g("c1")*g("d"))
	case "steiner_cut_edges":
		return strconv.Itoa(g("a") * g("b"))
	case "steiner_capacity_expansion":
		arcs := (g("d") + g("u") - 1) / g("u")
		return strconv.Itoa(arcs * g("f"))

	// Inventory and supply
	case "eoq_order_quantity":
		return refFmt(math.Sqrt(2*gf("D")*gf("K")/gf("h")), 2)
	case "eoq_total_variable_cost":
		return refFmt(math.Sqrt(2*gf("D")*gf("K")*gf("h")), 2)
	case "eoq_orders_per_year":
		return refFmt(math.Sqrt(gf("D")*gf("h")/(2*gf("K"))), 2)
	case "lot_epq":
		return refFmt(math.Sqrt(2*gf("D")*gf("K")*gf("p")/(gf("h")*(gf("p")-gf("d")))), 2)
	case "lot_discount_total_cost":
		return refFmt(gf("D")*gf("P")+gf("K")*gf("D")/gf("Q")+(gf("h")/100)*gf("P")*gf("Q")/2, 2)
	case "lot_discount_ordering_cost":
		orders := (g("D") + g("Qmin") - 1) / g("Qmin")
		return strconv.Itoa(orders * g("K"))
	case "ww_three_period_cost":
		K, h := g("K"), g("h")
		d2, d3 := g("d2"), g("d3")
		vals := []int{3 * K, 2*K + h*d2, 2*K + h*d3, K + h*d2 + 2*h*d3}
		best := vals[0]
		for _, v := range vals[1:] {
			if v < best {
				best = v
			}
		}
		return strconv.Itoa(best)
	case "ww_two_period_plan_cost":
		return strconv.Itoa(g("K") + g("h")*g("d2"))
	case "ww_order_schedule_count":
		return strconv.Itoa(refChoose(g("T")-1, g("k")-1))
	case "newsvendor_fractile":
		return refFmt((gf("p")-gf("c"))/(gf("p")-gf("s")), 4)
	case "newsvendor_uniform_quantity":
		fr := (gf("p") - gf("c")) / (gf("p") - gf("s"))
		return strconv.Itoa(int(math.Ceil(gf("N") * fr)))
	case "newsvendor_expected_overage":
		return refFmt(gf("co")*gf("Q")*(gf("Q")-1)/(2*gf("N")), 2)
	case "basestock_level_stochastic":
		return refFmt(gf("d")*gf("L")+gf("z")*gf("sigma")*math.Sqrt(gf("L")), 2)
	case "basestock_order_quantity":
		q := g("S") - g("H") - g("P")
		if q < 0 {
			q = 0
		}
		return strconv.Itoa(q)
	case "basestock_deterministic_level":
		return strconv.Itoa(g("d") * (g("L") + g("R")))
	case "ss_order_quantity":
		return strconv.Itoa(g("S") - g("x"))
	case "ss_reorder_point":
		return strconv.Itoa(g("d")*g("L") + g("ss"))
	case "ss_annual_ordering_cost":
		return refFmt(gf("K")*gf("D")/gf("Q"), 2)
	case "qr_safety_stock":
		return refFmt(gf("z")*gf("sigma")*math.Sqrt(gf("L")), 2)
	case "qr_reorder_point":
		return refFmt(gf("d")*gf("L")+gf("z")*gf("sigma")*math.Sqrt(gf("L")), 2)
	case "qr_average_inventory":
		return refFmt(gf("Q")/2+gf("z")*gf("sigma")*math.Sqrt(gf("L")), 2)
	case "pooling_safety_stock":
		return refFmt(gf("z")*gf("sigma")*math.Sqrt(gf("k")), 2)
	case "pooling_safety_saving":
		return refFmt(gf("z")*gf("sigma")*(gf("k")-math.Sqrt(gf("k"))), 2)
	case "pooling_cv_percent":
		return refFmt(100*gf("sigma")/(gf("mu")*math.Sqrt(gf("k"))), 2)
	case "echelon_total_lead_time":
		return strconv.Itoa(g("l1") + g("l2") + g("l3"))
	case "echelon_pipeline_inventory":
		return strconv.Itoa(g("d") * (g("l1") + g("l2")))
	case "echelon_safety_stock":
		return refFmt(gf("z")*math.Sqrt(gf("v1")*gf("L1")+gf("v2")*gf("L2")), 2)
	case "bullwhip_ma_ratio":
		L, p := gf("L"), gf("p")
		return refFmt(1+2*L/p+2*L*L/(p*p), 2)
	case "bullwhip_exp_smoothing":
		a := gf("a")
		return refFmt(a*gf("d")/100+(100-a)*gf("f")/100, 2)
	case "bullwhip_order_variance":
		L, p := gf("L"), gf("p")
		return refFmt(gf("v")*(1+2*L/p+2*L*L/(p*p)), 2)

	// Queueing
	case "little_l_from_lambda_w":
		return refFmt(gf("lam")*gf("W")/60, 2)
	case "little_w_from_l_lambda":
		return refFmt(60*gf("L")/gf("lam"), 2)
	case "little_lq_from_lambda_wq":
		return refFmt(gf("lam")*gf("Wq")/60, 2)
	case "mm1_utilization":
		return refFmt(gf("lam")/gf("mu"), 2)
	case "mm1_mean_system":
		return refFmt(gf("lam")/(gf("mu")-gf("lam")), 2)
	case "mm1_mean_queue":
		return refFmt(gf("lam")*gf("lam")/(gf("mu")*(gf("mu")-gf("lam"))), 2)
	case "mmc_utilization":
		return refFmt(gf("lam")/(gf("c")*gf("mu")), 2)
	case "mmc_p0", "mmc_erlang_c":
		lam, mu, c := g("lam"), g("mu"), g("c")
		a := float64(lam) / float64(mu)
		rho := float64(lam) / float64(c*mu)
		sum := 0.0
		term := 1.0
		for n := 0; n < c; n++ {
			if n > 0 {
				term *= a / float64(n)
			}
			sum += term
		}
		last := term * a / float64(c)
		p0 := 1.0 / (sum + last/(1-rho))
		if kind == "mmc_p0" {
			return refFmt(p0, 4)
		}
		return refFmt(last/(1-rho)*p0, 4)
	case "erlang_b_blocking":
		a, c := g("a"), g("c")
		sum := 1.0
		term := 1.0
		for n := 1; n <= c; n++ {
			term *= float64(a) / float64(n)
			sum += term
		}
		return refFmt(term/sum, 4)
	case "finite_buffer_pk_blocking", "finite_buffer_throughput":
		rho := gf("lam") / gf("mu")
		K := gf("K")
		pk := (1 - rho) * math.Pow(rho, K) / (1 - math.Pow(rho, K+1))
		if kind == "finite_buffer_pk_blocking" {
			return refFmt(pk, 4)
		}
		return refFmt(gf("lam")*(1-pk), 2)
	case "mg1_pk_wq_variance":
		lam, s, v := gf("lam"), gf("s"), gf("v")
		rho := lam * s / 60.0
		return refFmt((lam/60.0)*(v+s*s)/(2*(1-rho)), 2)
	case "mg1_pk_wq_cv":
		lam, s, cs2 := gf("lam"), gf("s"), gf("cs2")
		rho := lam * s / 60.0
		mu := 60.0 / s
		WqHr := rho * (1 + cs2) / (2 * (mu - lam))
		return refFmt(60*WqHr, 2)
	case "mg1_pk_lq":
		lam, s, cs2 := gf("lam"), gf("s"), gf("cs2")
		rho := lam * s / 60.0
		mu := 60.0 / s
		WqHr := rho * (1 + cs2) / (2 * (mu - lam))
		return refFmt(lam*WqHr, 2)
	case "priority_cmu_difference":
		return strconv.Itoa(g("c1")*g("mu1") - g("c2")*g("mu2"))
	case "priority_residual_wait":
		return refFmt(60*(gf("lam1")/(gf("mu1")*gf("mu1"))+gf("lam2")/(gf("mu2")*gf("mu2"))), 2)
	case "priority_high_class_wait":
		rho1 := gf("lam1") / gf("mu1")
		w0 := 60 * (gf("lam1")/(gf("mu1")*gf("mu1")) + gf("lam2")/(gf("mu2")*gf("mu2")))
		return refFmt(w0/(1-rho1), 2)
	case "burke_tandem_p0_second":
		return refFmt(1-gf("lam")/gf("mu2"), 2)
	case "burke_tandem_total_system":
		r1, r2 := gf("lam")/gf("mu1"), gf("lam")/gf("mu2")
		return refFmt(r1/(1-r1)+r2/(1-r2), 2)
	case "burke_tandem_total_time":
		return refFmt(60*(1/(gf("mu1")-gf("lam"))+1/(gf("mu2")-gf("lam"))), 2)
	case "jackson_traffic_node2":
		return refFmt(gf("r2")+gf("p")*gf("r1")/100, 2)
	case "jackson_node_utilization":
		lam2 := gf("r2") + gf("p")*gf("r1")/100
		return refFmt(lam2/gf("mu2"), 2)
	case "jackson_both_empty":
		r1, r2 := gf("lam1")/gf("mu1"), gf("lam2")/gf("mu2")
		return refFmt((1-r1)*(1-r2), 4)
	case "gn_mva_throughput", "gn_mva_node_queue":
		N, s1, s2 := g("N"), gf("s1"), gf("s2")
		q1, q2 := 0.0, 0.0
		X := 0.0
		for n := 1; n <= N; n++ {
			r1 := s1 * (1 + q1)
			r2 := s2 * (1 + q2)
			X = float64(n) / (r1 + r2)
			q1 = X * r1
			q2 = X * r2
		}
		if kind == "gn_mva_throughput" {
			return refFmt(X, 3)
		}
		return refFmt(q1, 2)
	case "gn_bottleneck_throughput":
		maxS := math.Max(gf("s1"), math.Max(gf("s2"), gf("s3")))
		return refFmt(1/maxS, 4)
	case "kingman_wq":
		rho := gf("lam") / gf("mu")
		return refFmt(60*(rho/(1-rho))*((gf("ca2")+gf("cs2"))/2)/gf("mu"), 2)
	case "kingman_lq":
		rho := gf("lam") / gf("mu")
		return refFmt(gf("lam")*(rho/(1-rho))*((gf("ca2")+gf("cs2"))/2)/gf("mu"), 2)
	case "kingman_heavy_traffic_wq":
		return refFmt(9*((gf("ca2")+gf("cs2"))/2)*gf("s"), 2)

	// MDP and dynamic programming
	case "fdp_max_two_actions":
		return strconv.Itoa(max(g("r1")+g("v1"), g("r2")+g("v2")))
	case "fdp_expectation_backup":
		return refFmt(gf("r")+gf("p")*gf("V1")/100+(100-gf("p"))*gf("V2")/100, 2)
	case "fdp_finite_geometric":
		beta := gf("b") / 100
		return refFmt(gf("r")*(1-math.Pow(beta, gf("T")))/(1-beta), 2)
	case "dmdp_alternating_value":
		beta := gf("b") / 100
		return refFmt((gf("r1")+beta*gf("r2"))/(1-beta*beta), 2)
	case "dmdp_bellman_max":
		beta := gf("b") / 100
		return refFmt(math.Max(gf("r1")+beta*gf("V1"), gf("r2")+beta*gf("V2")), 2)
	case "dmdp_discounted_cashflow":
		beta := (100 - gf("b")) / 100
		return refFmt(gf("r")*math.Pow(beta, gf("T")), 2)
	case "vi_error_residual_bound":
		beta := gf("b") / 100
		return refFmt(math.Pow(beta, gf("k"))*gf("delta")/(1-beta), 4)
	case "vi_contraction_bound":
		beta := gf("b") / 100
		return refFmt(math.Pow(beta, gf("k"))*gf("D"), 4)
	case "vi_iterations_to_tolerance":
		beta := gf("b") / 100
		eps := gf("epsMilli") / 1000
		ratio := eps * (1 - beta) / gf("delta")
		k := int(math.Ceil(math.Log(ratio) / math.Log(beta)))
		if k < 1 {
			k = 1
		}
		return strconv.Itoa(k)
	case "pi_policy_evaluation_loop":
		return refFmt(gf("r")/(1-(gf("b")/100)*(gf("pStay")/100)), 2)
	case "pi_advantage_comparison":
		beta := gf("b") / 100
		return refFmt((gf("r1")+beta*gf("V1"))-(gf("r2")+beta*gf("V2")), 2)
	case "pi_policy_count":
		return strconv.Itoa(refPow(g("A"), g("S")))
	case "lpmdp_constraint_count":
		return strconv.Itoa(g("n") * g("m"))
	case "lpmdp_bellman_slack":
		return refFmt(gf("V")-(gf("r")+gf("b")*gf("Vnext")/100), 2)
	case "lpmdp_dual_total_reward":
		return refFmt(gf("r")/(1-gf("b")/100), 2)
	case "avg_reward_cycle_mean":
		return refFmt((gf("r1")+gf("r2")+gf("r3"))/3, 2)
	case "avg_reward_relative_span":
		return strconv.Itoa(max(g("h1"), max(g("h2"), g("h3"))) - min(g("h1"), min(g("h2"), g("h3"))))
	case "avg_reward_stationary_weighted":
		return refFmt((gf("p")/100)*gf("r1")+(1-gf("p")/100)*gf("r2"), 2)
	case "optimal_stop_fixed_threshold":
		n, r := g("n"), g("r")
		sum := 0.0
		for j := r; j <= n-1; j++ {
			sum += 1 / float64(j)
		}
		return refFmt(float64(r)/float64(n)*sum, 4)
	case "optimal_stop_best_cutoff":
		n := g("n")
		bestR := 1
		bestP := -1.0
		for r := 1; r < n; r++ {
			sum := 0.0
			for j := r; j <= n-1; j++ {
				sum += 1 / float64(j)
			}
			p := float64(r) / float64(n) * sum
			if p > bestP+1e-15 {
				bestP = p
				bestR = r
			}
		}
		return strconv.Itoa(bestR)
	case "optimal_stop_two_stage":
		cont := (gf("a") + gf("b") + gf("c")) / 3
		return refFmt(math.Max(gf("v"), cont), 2)
	case "bandit_kl_divergence":
		p := gf("p") / 100
		q := gf("q") / 100
		return refFmt(p*math.Log(p/q)+(1-p)*math.Log((1-p)/(1-q)), 4)
	case "bandit_cumulative_regret":
		return strconv.Itoa(g("n1")*g("d1") + (g("T")-g("n1"))*g("d2"))
	case "bandit_ucb1_bonus":
		return refFmt(math.Sqrt(2*math.Log(gf("T"))/gf("n")), 4)
	case "gittins_ucb_index":
		return refFmt(gf("s")/gf("n")+math.Sqrt(2*math.Log(gf("T"))/gf("n")), 4)
	case "gittins_two_period_index":
		beta := gf("b") / 100
		avg := (gf("r0") + beta*gf("r1")) / (1 + beta)
		return refFmt(math.Max(gf("r0"), avg), 2)
	case "gittins_ucb_difference":
		T := gf("T")
		s1 := gf("m1") + math.Sqrt(2*math.Log(T)/gf("n1"))
		s2 := gf("m2") + math.Sqrt(2*math.Log(T)/gf("n2"))
		return refFmt(s1-s2, 4)
	case "adp_state_space_size":
		return strconv.Itoa(refPow(g("m"), g("k")))
	case "adp_polynomial_basis_count":
		return strconv.Itoa(refChoose(g("n")+g("d"), g("d")))
	case "adp_monte_carlo_standard_error":
		return refFmt(gf("s")/math.Sqrt(gf("M")), 3)

	// Reliability and simulation
	case "coherent_series_three":
		return refFmt(gf("p1")*gf("p2")*gf("p3")/10000, 2)
	case "coherent_parallel_three":
		return refFmt(100-(100-gf("p1"))*(100-gf("p2"))*(100-gf("p3"))/10000, 2)
	case "coherent_series_parallel":
		r1, r2, r3 := gf("p1")/100, gf("p2")/100, gf("p3")/100
		return refFmt(100*(1-(1-r1*r2)*(1-r3)), 2)
	case "kon_reliability_binomial":
		n, k, p := g("n"), g("k"), gf("p")/100
		rel := 0.0
		for i := k; i <= n; i++ {
			rel += float64(refChoose(n, i)) * math.Pow(p, float64(i)) * math.Pow(1-p, float64(n-i))
		}
		return refFmt(rel, 4)
	case "kon_expected_working":
		return refFmt(gf("n")*gf("p")/100, 2)
	case "kon_failure_tolerance":
		return strconv.Itoa(g("n") - g("k"))
	case "birnbaum_series_importance":
		return refFmt(gf("p2")*gf("p3")/10000, 4)
	case "birnbaum_parallel_importance":
		return refFmt((100-gf("p2"))*(100-gf("p3"))/10000, 4)
	case "birnbaum_voting_importance":
		p := gf("p") / 100
		return refFmt(6*p*(1-p), 4)
	case "renewal_reward_rate":
		return refFmt(gf("R")/gf("L"), 2)
	case "renewal_age_replacement_rate":
		q := gf("q") / 100
		qT := math.Pow(q, gf("T"))
		expCost := gf("cf")*(1-qT) + gf("cp")*qT
		expLen := (1 - qT) / (1 - q)
		return refFmt(expCost/expLen, 2)
	case "renewal_cumulative_reward":
		return strconv.Itoa((g("t") / g("L")) * g("R"))
	case "block_replacement_cost_rate":
		return refFmt((gf("cp")+gf("cf")*gf("f"))/gf("T"), 2)
	case "inspection_total_cost":
		return strconv.Itoa((g("H") / g("T")) * g("ci"))
	case "block_preventive_total_cost":
		return strconv.Itoa((g("H") / g("T")) * g("cp"))
	case "des_deterministic_arrivals":
		return strconv.Itoa(g("T") / g("d"))
	case "des_merged_event_count":
		return strconv.Itoa((g("r1") + g("r2")) * g("H"))
	case "des_fcfs_completion_time":
		start2 := max(g("a2"), g("a1")+g("s"))
		return strconv.Itoa(start2 + g("s"))
	case "invtransform_exponential":
		return refFmt(-math.Log(gf("u")/100)/gf("lam"), 4)
	case "invtransform_discrete_uniform":
		return strconv.Itoa(int(math.Ceil(gf("u") * gf("n") / 100)))
	case "invtransform_expected_proposals":
		return refFmt(100*gf("r")/gf("p"), 2)
	case "crn_antithetic_pair_variance":
		return refFmt(gf("v")*(1-gf("m")/100)/2, 4)
	case "crn_difference_variance":
		return refFmt(2*gf("v")*(1-gf("r")/100), 4)
	case "crn_antithetic_standard_error":
		return refFmt(math.Sqrt(gf("v")*(1-gf("m")/100)/(2*gf("N"))), 4)
	case "control_variate_adjusted_mean":
		return refFmt(gf("Ybar")+gf("b")/100*(gf("muX")-gf("Xbar")), 2)
	case "control_variate_residual_variance":
		return refFmt(gf("v")*(1-math.Pow(gf("r")/100, 2)), 2)
	case "stratified_standard_error":
		return refFmt(math.Sqrt(gf("v")/(gf("K")*gf("ni"))), 4)
	case "steady_batch_means_se":
		return refFmt(gf("s")/math.Sqrt(gf("b")), 4)
	case "steady_confidence_halfwidth":
		return refFmt(1.96*gf("s")/math.Sqrt(gf("b")), 3)
	case "steady_warmup_bias_decay":
		return refFmt(gf("B")*math.Pow(gf("rho")/100, gf("w")), 4)
	}
	t.Fatalf("unhandled kind %q", kind)
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true, "unit": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 operations research concepts, got %d", len(waveIDs))
	}
	seenKinds := map[string]bool{}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" || strings.TrimSpace(p.Explanation) == "" {
					t.Fatalf("%s kp%d: blank question, answer or explanation", id, kp)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if strings.TrimSpace(p.Facts["unit"]) == "" {
					t.Fatalf("%s kp%d: missing unit fact", id, kp)
				}
				seenKinds[p.Facts["kind"]] = true
				want := recomputeIndependent(t, p.Facts)
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %q (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q missing from question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestModelInvariantsAndGraderCompatibility(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				ans, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(ans) || math.IsInf(ans, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own answer %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty string", id, kp)
				}
				switch p.Facts["kind"] {
				case "mm1_utilization", "mmc_utilization":
					if ans <= 0 || ans >= 1 {
						t.Fatalf("%s kp%d (%s): utilization %v outside (0,1)", id, kp, p.Facts["kind"], ans)
					}
				case "mmc_p0", "mmc_erlang_c", "erlang_b_blocking", "finite_buffer_pk_blocking", "jackson_both_empty",
					"kon_reliability_binomial", "birnbaum_series_importance", "birnbaum_parallel_importance",
					"newsvendor_fractile":
					if ans < 0 || ans > 1 {
						t.Fatalf("%s kp%d (%s): probability %v outside [0,1]", id, kp, p.Facts["kind"], ans)
					}
					if p.Facts["kind"] == "mmc_p0" || p.Facts["kind"] == "mmc_erlang_c" {
						if testFactInt(t, p.Facts, "lam") >= testFactInt(t, p.Facts, "c")*testFactInt(t, p.Facts, "mu") {
							t.Fatalf("%s kp%d: unstable M/M/c instance", id, kp)
						}
					}
					if p.Facts["kind"] == "finite_buffer_pk_blocking" {
						if testFactInt(t, p.Facts, "lam") >= testFactInt(t, p.Facts, "mu") {
							t.Fatalf("%s kp%d: finite buffer requires lam < mu", id, kp)
						}
					}
				case "birnbaum_voting_importance":
					if ans < 0 || ans > 1.5 {
						t.Fatalf("%s kp%d (%s): voting importance %v outside [0,1.5]", id, kp, p.Facts["kind"], ans)
					}
				case "coherent_series_three", "coherent_parallel_three", "coherent_series_parallel", "pooling_cv_percent":
					if ans < 0 || ans > 100 {
						t.Fatalf("%s kp%d (%s): percent %v outside [0,100]", id, kp, p.Facts["kind"], ans)
					}
				case "mcf_shared_arc_cap":
					if ans > float64(testFactInt(t, p.Facts, "C")) || ans > float64(testFactInt(t, p.Facts, "d1")+testFactInt(t, p.Facts, "d2")) {
						t.Fatalf("%s kp%d: shared arc capacity exceeded", id, kp)
					}
				case "mcf_parallel_arc_cost":
					if ans < 0 {
						t.Fatalf("%s kp%d: negative flow cost %v", id, kp, ans)
					}
				case "eoq_order_quantity", "lot_epq":
					if ans <= 0 {
						t.Fatalf("%s kp%d (%s): order quantity %v must be positive", id, kp, p.Facts["kind"], ans)
					}
				case "crash_slope":
					if testFactInt(t, p.Facts, "nt") <= testFactInt(t, p.Facts, "ct") || testFactInt(t, p.Facts, "cc") <= testFactInt(t, p.Facts, "nc") {
						t.Fatalf("%s kp%d: crash parameters violate monotonicity", id, kp)
					}
				case "finite_buffer_throughput":
					if testFactInt(t, p.Facts, "lam") >= testFactInt(t, p.Facts, "mu") {
						t.Fatalf("%s kp%d: finite buffer requires lam < mu", id, kp)
					}
				case "pert_expected_time", "pert_z_score":
					if testFactInt(t, p.Facts, "a") > testFactInt(t, p.Facts, "m") || testFactInt(t, p.Facts, "m") > testFactInt(t, p.Facts, "b") {
						t.Fatalf("%s kp%d: PERT estimates must satisfy a <= m <= b", id, kp)
					}
				}
				if strings.Contains(p.Answer, ".") {
					decimals := len(p.Answer) - strings.Index(p.Answer, ".") - 1
					delta := 0.2 * math.Pow10(-decimals)
					near := strconv.FormatFloat(ans+delta, 'f', decimals+1, 64)
					if nr := router.Grade(grader.GradingNumeric, p.Answer, near); !nr.Correct {
						t.Fatalf("%s kp%d: numeric grader rejected near %q for %q", id, kp, near, p.Answer)
					}
				}
			}
		}
	}
}

func TestQualityGateAndVarietyFloors(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})

	// 1. Quality gate: zero rejects and zero warnings across all 50 x 3 KPs (5 draws each).
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 5; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: quality-gated GenerateContext failed: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					QuestionID:   fmt.Sprintf("%s:kp%d:%d", id, kp, draw),
					ConceptID:    id,
					ConceptTitle: id,
					Domain:       "operations_research",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality disposition=%s findings=%v (Q=%q A=%q E=%q)", id, kp, res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and >= 5 distinct questions in 12 draws per KP.
	for _, id := range waveIDs {
		first := make([]string, 3)
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, Seed: 4242, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d seeded: %v", id, kp, err)
			}
			first[kp-1] = p.Question
			batch, err := reg.BatchGenerateContext(id, 12, generator.GeneratorContext{Difficulty: 0.5, Seed: int64(5000 + kp), KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d batch: %v", id, kp, err)
			}
			seen := map[string]bool{}
			for _, bp := range batch {
				seen[bp.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 12 draws", id, kp, len(seen))
			}
		}
		if first[0] == first[1] || first[1] == first[2] || first[0] == first[2] {
			t.Fatalf("%s: same seeded question across ordinals: %q | %q | %q", id, first[0], first[1], first[2])
		}
	}

	// 3. Variety floors from ../all/variety_baseline.json across 5 runs of 60 draws.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety_baseline.json: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety_baseline.json: %v", err)
	}
	reg.SetQualityGate(false)
	for _, id := range waveIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		minSeen := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s run %d draw %d: %v", id, run, draw, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < minSeen {
				minSeen = len(seen)
			}
		}
		if minSeen < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d < baseline floor %d", id, minSeen, floor)
		}
	}
}

func TestLatexAndProseHygiene(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBraced := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCmd := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmph := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	oxfordRE := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, pair := range []struct{ name, text string }{{"Question", p.Question}, {"Explanation", p.Explanation}} {
					if doubleBS.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, pair.name, pair.text)
					}
					if emojiRE.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, pair.name, pair.text)
					}
					for _, line := range strings.Split(pair.text, "\n") {
						if loc := oxfordRE.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, pair.name, line)
						}
					}
					canon := latex.Canonicalize(pair.text, latex.Generators)
					if hit := overescaped.FindString(canon); hit != "" {
						t.Fatalf("%s kp%d %s: overescaped number %q in %q", id, kp, pair.name, hit, canon)
					}
					for _, m := range escapedPair.FindAllStringSubmatch(canon, -1) {
						if !priceShaped.MatchString(m[1]) || numTimesV.MatchString(m[1]) {
							t.Fatalf("%s kp%d %s: bad escaped math span %q in %q", id, kp, pair.name, m[0], canon)
						}
					}
					for _, r := range latexnorm.Scan(canon) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						shapes := []*regexp.Regexp{proseBraced, proseCmd, proseEmph}
						if pair.name == "Question" {
							shapes = append(shapes, proseScript)
						}
						for _, re := range shapes {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw prose LaTeX %q in %q", id, kp, pair.name, hit, r.Content)
							}
						}
					}
				}
			}
		}
	}
}
