package gametheory

import "testing"

// recomputeIndependent recomputes every one of the 150 game theory families from
// Facts alone, without invoking any helper in the generator files.
func recomputeIndependent(t *testing.T, facts map[string]string) int {
	t.Helper()
	f := func(k string) int { return fInt(t, facts, k) }
	kind := facts["kind"]
	switch kind {
	case "nf_form_profiles":
		return f("m") * f("n")
	case "nf_form_maximin":
		return refMax(refMin(f("a"), f("b")), refMin(f("c"), f("d")))
	case "nf_form_affine":
		return f("a")*f("u") + f("b")
	case "nf_strict_dom_threshold":
		return refMax(f("b1"), f("b2")) + 1
	case "nf_strict_dom_removed":
		return (f("m") - 1) * (f("n") - 1)
	case "nf_strict_dom_payoff":
		return f("b1") + f("b2") + f("d1") + f("d2")
	case "nf_weak_dom_min":
		return f("b1") + f("d")
	case "nf_weak_dom_survivors":
		return (f("m") - 1) * (f("n") - 1)
	case "nf_weak_dom_actions":
		return f("t") + f("e")
	case "nf_br_pure":
		return refMax(f("a"), f("c"))
	case "nf_br_mixed_payoff":
		return (f("p")*f("a1") + (100-f("p"))*f("a2")) / 100
	case "nf_br_threshold":
		return 100 * (f("B2") - f("A2")) / (f("A1") - f("B1") + f("B2") - f("A2"))
	case "nf_nash_deviation_count":
		count := 0
		if f("c") > f("a") {
			count++
		}
		if f("f") > f("e") {
			count++
		}
		return count
	case "nf_nash_pure_count":
		count := 0
		if f("a") >= f("c") && f("e") >= f("f") {
			count++
		}
		if f("b") >= f("d") && f("f") >= f("e") {
			count++
		}
		if f("c") >= f("a") && f("g") >= f("h") {
			count++
		}
		if f("d") >= f("b") && f("h") >= f("g") {
			count++
		}
		return count
	case "nf_nash_unique_payoff":
		if !(f("a") > f("c") && f("b") > f("d") && f("e") > f("f") && f("g") > f("h")) {
			t.Fatalf("nf_nash_unique_payoff facts do not encode strict dominance: %v", facts)
		}
		return f("a")
	case "nf_mixed_expected":
		return (f("p")*f("a1") + (100-f("p"))*f("a2")) / 100
	case "nf_mixed_both":
		p, q := f("p"), f("q")
		return (p*q*f("a11") + p*(100-q)*f("a12") + (100-p)*q*f("a21") + (100-p)*(100-q)*f("a22")) / 10000
	case "nf_mixed_uniform":
		return f("a") + (f("b")/2)*(f("n")-1)
	case "nf_indiff_mix_percent":
		return 100 * (f("D") - f("C")) / (f("A") - f("C") + f("D") - f("B"))
	case "nf_indiff_support_pairs":
		return (refPow(2, f("m")) - 1) * (refPow(2, f("n")) - 1)
	case "nf_indiff_value":
		a, b, c, d := f("a"), f("b"), f("c"), f("d")
		return (a*d - b*c) / (a - b - c + d)
	case "nf_exist_simplex_dim":
		return f("n") * (f("m") - 1)
	case "nf_exist_degrees":
		return (f("m") - 1) + (f("n") - 1)
	case "nf_exist_profiles3":
		return f("a") * f("b") * f("c")
	case "nf_ce_missing_prob":
		return 100 - f("a") - f("b") - f("c")
	case "nf_ce_constraints":
		return f("n") * f("m") * (f("m") - 1)
	case "nf_ce_expected_payoff":
		return (f("p11")*f("u11") + f("p12")*f("u12") + f("p21")*f("u21") + f("p22")*f("u22")) / 100
	case "nf_pot_cost_change":
		return f("a") * (f("j") + 1 - f("k"))
	case "nf_pot_total_cost":
		k1, k2 := f("k1"), f("k2")
		return f("a")*k1*k1 + f("b")*k2*k2
	case "nf_pot_rosenthal":
		k1, k2 := f("k1"), f("k2")
		return f("a")*k1*(k1+1)/2 + f("b")*k2*(k2+1)/2

	// extensive form
	case "ef_tree_terminals":
		return refPow(f("b"), f("d"))
	case "ef_tree_strategies":
		return refPow(f("a"), f("h"))
	case "ef_tree_edges":
		b, d := f("b"), f("d")
		return b * (refPow(b, d) - 1) / (b - 1)
	case "ef_bi_last_mover":
		return refMax(f("u"), f("v"))
	case "ef_bi_rollback":
		return refMax(f("u1"), refMin(f("u2"), f("u3")))
	case "ef_bi_takeaway":
		return f("n") % 3
	case "ef_spne_proper_subgames":
		b, d := f("b"), f("d")
		return (refPow(b, d)-1)/(b-1) - 1
	case "ef_spne_tree_value":
		return refMax(refMin(f("a"), f("b")), refMin(f("c"), f("d")))
	case "ef_spne_entry":
		if f("f") >= f("a") {
			return f("o")
		}
		return f("e")
	case "ef_cred_stackelberg":
		return (f("A") - f("c")) / 4
	case "ef_cred_threat_gain":
		return f("f") - f("a")
	case "ef_cred_deterrence":
		return f("M") - f("D") - f("C")
	case "ef_finrep_total":
		return f("T") * f("u")
	case "ef_finrep_unravel":
		return f("T") * f("d")
	case "ef_finrep_last_gain":
		return f("t") - f("c")
	case "ef_infrep_pv_const":
		return f("u") * f("b") / (f("b") - f("a"))
	case "ef_infrep_continuation":
		return f("a") * f("u") / (f("b") - f("a"))
	case "ef_infrep_alternating":
		return (4*f("a") + 2*f("b")) / 3
	case "ef_grim_threshold":
		return 100 * (f("d") - f("c")) / (f("d") - f("p"))
	case "ef_grim_deviation_value":
		return f("d") + f("a")*f("p")/(f("b")-f("a"))
	case "ef_grim_net_gain":
		return f("d") - 5*f("c") + 4*f("p")
	case "ef_folk_convex_combo":
		return (f("p")*f("a") + (100-f("p"))*f("b")) / 100
	case "ef_folk_cycle_average":
		return (f("a") + f("b") + f("c")) / 3
	case "ef_folk_minmax":
		return refMax(refMin(f("a"), f("b")), refMin(f("c"), f("d")))
	case "ef_rub_pie_payoff":
		return f("P") * f("q") / (f("p") + f("q"))
	case "ef_rub_delayed_agreement":
		return f("S") / refPow(2, f("k"))
	case "ef_rub_breakdown":
		return 100 * f("u") / f("q")
	case "ef_kuhn_pure_count":
		return refPow(f("a"), f("h"))
	case "ef_kuhn_path_prob":
		return f("p") * f("q") * f("r") / 1000
	case "ef_kuhn_behavior_payoff":
		cont := (f("q")*f("u2") + (100-f("q"))*f("u3")) / 100
		return (f("p")*f("u1") + (100-f("p"))*cont) / 100

	// incomplete information
	case "inc_bayes_prior_payoff":
		return (f("p")*f("a") + (100-f("p"))*f("b")) / 100
	case "inc_bayes_strategy_profiles":
		return refPow(f("a1"), f("t1")) * refPow(f("a2"), f("t2"))
	case "inc_bayes_type_average":
		return f("a") + (f("b")/2)*(f("n")-1)
	case "inc_bnash_threshold":
		return 100 * (f("BY") - f("AY")) / (f("AX") - f("BX") + f("BY") - f("AY"))
	case "inc_bnash_indiff_payoff":
		d := f("AX") - f("BX") + f("BY") - f("AY")
		return ((f("BY")-f("AY"))*f("AX") + (f("AX")-f("BX"))*f("AY")) / d
	case "inc_bnash_exante":
		return (f("p")*f("u1") + (100-f("p"))*f("u2")) / 100
	case "inc_sig_mimic_gain":
		return f("w") - f("c")*f("e")
	case "inc_sig_separating_payoff":
		return f("w") - f("c")*f("e")
	case "inc_sig_min_education":
		return f("w") / f("c")
	case "inc_pbe_posterior":
		return 100 * f("h") / (f("h") + f("l"))
	case "inc_pbe_belief_payoff":
		return (f("p")*f("a") + (100-f("p"))*f("b")) / 100
	case "inc_pbe_threshold_belief":
		return 100 * (f("B2") - f("A2")) / (f("A1") - f("B1") + f("B2") - f("A2"))
	case "inc_sp_separating_net":
		return f("wH") - f("cH")*f("e") - f("wL")
	case "inc_sp_pooling_wage":
		return (f("p")*f("wH") + (100-f("p"))*f("wL")) / 100
	case "inc_sp_max_separating_edu":
		return (f("wH") - f("wL")) / (2 * f("cL"))
	case "inc_ct_partitions":
		return refChoose(f("m")-1, f("k")-1)
	case "inc_ct_babbling_payoff":
		return (f("p")*f("a") + (100-f("p"))*f("b")) / 100
	case "inc_ct_value_info":
		return (f("u1")+f("u2"))/2 - f("b")
	case "inc_screen_expected_value":
		return (f("p")*f("vH") + (100-f("p"))*f("vL")) / 100
	case "inc_screen_surplus":
		return f("v") - f("p")
	case "inc_screen_min_high_fraction":
		return 100 * (f("T") - f("vL")) / (f("vH") - f("vL"))
	case "inc_mh_min_bonus":
		return 100 * (f("cH") - f("cL")) / (f("pH") - f("pL"))
	case "inc_mh_principal_profit":
		return f("p") * (f("V") - f("b")) / 100
	case "inc_mh_agent_rent":
		return f("p")*f("B")/100 - f("cH")
	case "inc_gg_attack_threshold":
		return f("c") + f("o") + 1
	case "inc_gg_posterior_mean":
		return (f("a") + f("b")) / 2
	case "inc_gg_signal_mean":
		return (f("p")*f("s") + (100-f("p"))*f("mu")) / 100
	case "inc_rep_survival_count":
		C, q := f("C"), f("q")
		if f("n") == 2 {
			return C * q * q / 10000
		}
		return C * q * q * q / 1000000
	case "inc_rep_mimic_gain":
		return f("k") * (f("d") - f("e"))
	case "inc_rep_value":
		return f("q")*f("B")/100 - f("C")

	// cooperative
	case "coop_tu_coalition_value":
		k := f("k")
		return f("a")*k + f("b")*k*(k-1)/2
	case "coop_tu_cost_saving":
		k, F, m := f("k"), f("F"), f("m")
		return k*(F+m) - (F + m*k)
	case "coop_tu_distinguished_containing":
		return refPow(2, f("n")-f("k"))
	case "coop_core_max_x3":
		return f("V") - f("v1") - f("v2")
	case "coop_core_min_x2":
		return refMax(f("v12")-f("x1"), f("v2"))
	case "coop_core_min_grand":
		return 3 * f("p") / 2
	case "coop_bs_balanced_weight":
		return 3 * f("p") / 2
	case "coop_bs_surplus":
		return f("V") - 3*f("p")/2
	case "coop_bs_gap":
		return refMax(0, 3*f("p")/2-f("V"))
	case "coop_shapley_3player":
		return (2*f("v1") + (f("v12") - f("v2")) + (f("v13") - f("v3")) + 2*(f("vN")-f("v23"))) / 6
	case "coop_shapley_quadratic":
		return f("a") + f("b")*f("n")
	case "coop_shapley_linearity":
		return f("a") + f("b")
	case "coop_banzhaf_pivotal_count":
		return refPivotal3(f("w1"), f("w2"), f("w3"), f("q"), 0)
	case "coop_banzhaf_total_pivotal":
		w1, w2, w3, q := f("w1"), f("w2"), f("w3"), f("q")
		return refPivotal3(w1, w2, w3, q, 0) + refPivotal3(w1, w2, w3, q, 1) + refPivotal3(w1, w2, w3, q, 2)
	case "coop_banzhaf_index_percent":
		w1, w2, w3, q := f("w1"), f("w2"), f("w3"), f("q")
		raw1 := refPivotal3(w1, w2, w3, q, 0)
		total := raw1 + refPivotal3(w1, w2, w3, q, 1) + refPivotal3(w1, w2, w3, q, 2)
		if total == 0 {
			return 0
		}
		return (100*raw1 + total/2) / total
	case "coop_nuc_excess":
		return f("vS") - f("x1") - f("x2")
	case "coop_nuc_least_core_excess":
		return f("p") - 2*f("V")/3
	case "coop_nuc_symmetric_share":
		return f("V") / f("n")
	case "coop_convex_marginal":
		return f("a") + f("b")*(2*f("k")+1)
	case "coop_convex_shapley":
		return f("a") + f("b")*f("n")
	case "coop_convex_core_slack":
		return f("b") * f("k") * (f("n") - f("k"))
	case "coop_match_partial_matching":
		return refFalling(f("m"), f("n"))
	case "coop_match_blocking_pairs":
		n := f("n")
		return n*n - n
	case "coop_match_max_proposals":
		return f("n") * f("n")
	case "coop_ttc_remaining_agents":
		return f("n") - f("k")
	case "coop_ttc_assignments":
		return refFalling(f("m"), f("n"))
	case "coop_ttc_preference_lists":
		return refFalling(f("m"), f("k"))
	case "coop_coal_per_member":
		return f("a") + f("b")*f("k")
	case "coop_coal_deviation_gain":
		return (f("B") - f("C")) - (f("B") - f("C")*f("k"))
	case "coop_coal_structure_count":
		return f("n") / f("k")

	// mechanisms and auctions
	case "mech_sc_pairwise_count":
		return refChoose(f("m"), 2)
	case "mech_sc_borda_points":
		return f("m") - f("r")
	case "mech_sc_pairwise_margin":
		return f("a") + f("c") - f("b")
	case "mech_arrow_pairwise_checks":
		return f("m") * (f("m") - 1)
	case "mech_arrow_rank_position_count":
		return refFact(f("m") - 1)
	case "mech_arrow_dictators":
		return f("n")
	case "mech_gs_dictators":
		return f("n")
	case "mech_gs_coalitions":
		return refChoose(f("n"), f("k"))
	case "mech_gs_manip_gain":
		return f("v") - f("u")
	case "mech_rev_type_profiles":
		return refPow(f("T"), f("n"))
	case "mech_rev_ic_constraints":
		return f("n") * f("T") * (f("T") - 1)
	case "mech_rev_expected_utility":
		return (f("p")*f("u1") + (100-f("p"))*f("u2")) / 100
	case "mech_vickrey_payment":
		return f("s")
	case "mech_vickrey_surplus":
		return refMax(0, f("v")-f("r"))
	case "mech_vickrey_next_bid":
		return f("r") + f("d")
	case "mech_fpd_uniform_bid":
		n, v := f("n"), f("v")
		return (n - 1) * v / n
	case "mech_fpd_surplus":
		return f("v") - f("b")
	case "mech_fpd_dutch_price":
		return f("P") - f("d")*f("t")
	case "mech_rev_uniform_revenue":
		n, V := f("n"), f("V")
		return (n - 1) * V / (n + 1)
	case "mech_reveq_utility":
		return f("p")*f("v")/100 - f("m")
	case "mech_rev_reserve_payment":
		return refMax(f("r"), f("s"))
	case "mech_myerson_virtual":
		return 2*f("v") - f("V")
	case "mech_myerson_reserve":
		return f("V") / 2
	case "mech_myerson_virtual_reserve":
		return 2*f("v") - f("V")
	case "mech_vcg_allocation_welfare":
		return refMax(f("a1")+f("b2"), f("a2")+f("b1"))
	case "mech_vcg_payment":
		return refMax(f("b1"), f("b2")) - f("b2")
	case "mech_vcg_pivotal_payment":
		return f("C") - f("s")
	case "mech_ms_gains_trade":
		return f("b") - f("s")
	case "mech_ms_split_surplus":
		return f("b") - f("p")
	case "mech_ms_expected_gains":
		return f("V") / 6
	}
	t.Fatalf("unknown kind %q", kind)
	return 0
}
