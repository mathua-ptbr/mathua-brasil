package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func reliabilitySimConcepts() []orGen {
	return []orGen{
		{id: "or.rel.coherent_systems", label: "Coherent reliability systems and structure functions", gen: genCoherentSystems},
		{id: "or.rel.k_out_of_n", label: "Series, parallel and k-out-of-n system reliability", gen: genKOutOfN},
		{id: "or.rel.birnbaum_importance", label: "Birnbaum importance and fault-tree analysis", gen: genBirnbaum},
		{id: "or.rel.renewal_reward", label: "Renewal-reward theorem and age replacement", gen: genRenewalReward},
		{id: "or.rel.block_maintenance", label: "Block replacement and inspection policies", gen: genBlockMaintenance},
		{id: "or.rel.des_architecture", label: "Discrete-event simulation and event-calendar scheduling", gen: genDESArchitecture},
		{id: "or.rel.inverse_transform", label: "Inverse-transform and acceptance-rejection sampling", gen: genInverseTransform},
		{id: "or.rel.crn_antithetic", label: "Common random numbers and antithetic variates", gen: genCRNAntithetic},
		{id: "or.rel.control_stratified", label: "Control variates and stratified simulation sampling", gen: genControlStratified},
		{id: "or.rel.steady_state_sim", label: "Warm-up bias, batch means and output confidence intervals", gen: genSteadyStateSim},
	}
}

func genCoherentSystems(kp int) generator.Problem {
	switch kp {
	case 1:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		rel := float64(p1*p2*p3) / 10000.0
		q := fmt.Sprintf("A series system has three independent components with reliabilities %d, %d and %d percent. What is the system reliability in percent?", p1, p2, p3)
		ex := fmt.Sprintf("A series system works only if every component works, so the reliability is $(%d/100)(%d/100)(%d/100)\\times 100 = %.2f$ percent.", p1, p2, p3, rel)
		return mkF2("coherent_series_three", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	case 2:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		rel := 100.0 - float64((100-p1)*(100-p2)*(100-p3))/10000.0
		q := fmt.Sprintf("A parallel system has three independent components with reliabilities %d, %d and %d percent. What is the system reliability in percent?", p1, p2, p3)
		ex := fmt.Sprintf("The system fails only if all three components fail: $100 - (1 - %d/100)(1 - %d/100)(1 - %d/100)\\times 100 = %.2f$ percent.", p1, p2, p3, rel)
		return mkF2("coherent_parallel_three", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	default:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		r1 := float64(p1) / 100.0
		r2 := float64(p2) / 100.0
		r3 := float64(p3) / 100.0
		rel := 100.0 * (1.0 - (1.0-r1*r2)*(1.0-r3))
		q := fmt.Sprintf("A coherent system has two parallel branches. The first branch consists of components with reliabilities %d and %d percent in series; the second branch is a single component with reliability %d percent. Assuming independence, compute system reliability in percent.", p1, p2, p3)
		ex := fmt.Sprintf("Branch 1 reliability is $%d/100 \\times %d/100 = %.4f$. Combining it in parallel with branch 2 gives $1 - (1 - %.4f)(1 - %.2f) = %.4f$ or %.2f percent.", p1, p2, r1*r2, r1*r2, r3, 1.0-(1.0-r1*r2)*(1.0-r3), rel)
		return mkF2("coherent_series_parallel", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	}
}

func genKOutOfN(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 8)
		k := limit(1, n)
		p := limit(10, 90)
		pf := float64(p) / 100.0
		rel := 0.0
		for i := k; i <= n; i++ {
			rel += float64(chooseInt(n, i)) * math.Pow(pf, float64(i)) * math.Pow(1.0-pf, float64(n-i))
		}
		q := fmt.Sprintf("A %d-out-of-%d system consists of %d identical independent components, each working with probability %d percent. Compute the probability that the system works.", k, n, n, p)
		ex := fmt.Sprintf("The system works if at least %d of the %d independent components succeed. Summing the binomial probabilities $\\sum_{i=%d}^{%d} C(%d,i)(%.2f)^i(%.2f)^{%d-i}$ gives %.4f.", k, n, k, n, n, pf, 1.0-pf, n, rel)
		return mkF4("kon_reliability_binomial", kp, q, rel, ex, map[string]int{"n": n, "k": k, "p": p}, "probability")
	case 2:
		n := limit(2, 100)
		p := limit(1, 99)
		expected := float64(n*p) / 100.0
		q := fmt.Sprintf("A system contains %d independent components, each working with probability %d percent. Compute the expected number of working components.", n, p)
		ex := fmt.Sprintf("By linearity of expectation, the expected count is $%d \\times %d/100 = %.2f$ components.", n, p, expected)
		return mkF2("kon_expected_working", kp, q, expected, ex, map[string]int{"n": n, "p": p}, "components")
	default:
		n := limit(3, 100)
		k := limit(1, n)
		failures := n - k
		q := fmt.Sprintf("A k-out-of-n system has %d components and requires at least %d of them to work. How many components may fail while the system still operates?", n, k)
		ex := fmt.Sprintf("Survival requires at least %d working components, so at most %d - %d = %d components may fail.", k, n, k, failures)
		return mkInt("kon_failure_tolerance", kp, q, failures, ex, map[string]int{"n": n, "k": k}, "components")
	}
}

func genBirnbaum(kp int) generator.Problem {
	switch kp {
	case 1:
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		imp := float64(p2*p3) / 10000.0
		q := fmt.Sprintf("In a three-component series system, the two other components have reliabilities %d and %d percent. Compute the Birnbaum importance of the remaining component.", p2, p3)
		ex := fmt.Sprintf("For a series system the Birnbaum importance of a component equals the product of the other component reliabilities: $(%d/100)(%d/100) = %.4f$.", p2, p3, imp)
		return mkF4("birnbaum_series_importance", kp, q, imp, ex, map[string]int{"p2": p2, "p3": p3}, "probability")
	case 2:
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		imp := float64((100-p2)*(100-p3)) / 10000.0
		q := fmt.Sprintf("In a three-component parallel system, the two other components have reliabilities %d and %d percent. Compute the Birnbaum importance of the remaining component.", p2, p3)
		ex := fmt.Sprintf("For a parallel system the Birnbaum importance of a component is the product of the failure probabilities of the other components: $((100-%d)/100)((100-%d)/100) = %.4f$.", p2, p3, imp)
		return mkF4("birnbaum_parallel_importance", kp, q, imp, ex, map[string]int{"p2": p2, "p3": p3}, "probability")
	default:
		p := limit(5, 95)
		ctx := pickStr([]string{"fault-tree redundancy block", "voting subsystem", "triple-modular controller", "redundant sensor triad", "majority logic block", "safety interlock group"})
		pf := float64(p) / 100.0
		imp := 6.0 * pf * (1.0 - pf)
		q := fmt.Sprintf("A %s is a 2-out-of-3 coherent system in which each component works with probability %d percent. Compute the Birnbaum importance of one component, $\\partial R/\\partial p_i = 6p(1-p)$.", ctx, p)
		ex := fmt.Sprintf("The reliability is $R(p) = 3p^2 - 2p^3$, whose derivative is $6p(1-p)$. With p = %.2f this is $6 \\times %.2f \\times %.2f = %.4f$.", pf, pf, 1.0-pf, imp)
		return mkF4("birnbaum_voting_importance", kp, q, imp, ex, map[string]int{"p": p}, "probability")
	}
}

func genRenewalReward(kp int) generator.Problem {
	switch kp {
	case 1:
		R := limit(10, 500)
		L := limit(1, 50)
		ctx := pickStr([]string{"machine overhaul cycle", "equipment renewal cycle", "service contract cycle", "vehicle replacement cycle", "pump maintenance cycle", "fleet renewal cycle"})
		rate := float64(R) / float64(L)
		q := fmt.Sprintf("A %s repeats independently, yielding reward %d at each renewal and lasting %d periods on average. By the renewal-reward theorem, compute the long-run average reward per period.", ctx, R, L)
		ex := fmt.Sprintf("The renewal-reward theorem gives $R/L = %d/%d = %.2f$ per period.", R, L, rate)
		return mkF2("renewal_reward_rate", kp, q, rate, ex, map[string]int{"R": R, "L": L}, "reward per period")
	case 2:
		qSurv := limit(20, 95)
		T := limit(1, 8)
		cp := limit(10, 80)
		cf := limit(100, 800)
		qf := float64(qSurv) / 100.0
		qT := math.Pow(qf, float64(T))
		expCost := float64(cf)*(1.0-qT) + float64(cp)*qT
		expLen := (1.0 - qT) / (1.0 - qf)
		rate := expCost / expLen
		q := fmt.Sprintf("An age-replacement policy replaces a unit at age %d periods or upon failure. Each period it survives with probability %d percent, independent of age. Preventive replacement costs %d and failure replacement costs %d. Compute the long-run average replacement cost per period.", T, qSurv, cp, cf)
		ex := fmt.Sprintf("Survival through %d periods has probability $%.2f^{%d} = %.4f$. Expected cost per cycle is $%d(1-%.4f) + %d(%.4f) = %.2f$ and expected cycle length is $(1-%.4f)/(1-%.2f) = %.4f$. The cost rate is %.2f.", T, qf, T, qT, cf, qT, cp, qT, expCost, qT, qf, expLen, rate)
		return mkF2("renewal_age_replacement_rate", kp, q, rate, ex, map[string]int{"q": qSurv, "T": T, "cp": cp, "cf": cf}, "cost per period")
	default:
		t := limit(20, 200)
		L := limit(2, minInt(30, t))
		R := limit(5, 100)
		rewards := (t / L) * R
		q := fmt.Sprintf("A renewal reward of %d is collected every deterministic cycle of length %d periods. Starting at time zero, what cumulative reward has been collected by time %d?", R, L, t)
		ex := fmt.Sprintf("There are floor(%d/%d) = %d completed cycles by time %d, each yielding %d, for a total of %d.", t, L, t/L, t, R, rewards)
		return mkInt("renewal_cumulative_reward", kp, q, rewards, ex, map[string]int{"t": t, "L": L, "R": R}, "reward")
	}
}

func genBlockMaintenance(kp int) generator.Problem {
	switch kp {
	case 1:
		cp := limit(20, 200)
		cf := limit(50, 500)
		f := limit(1, 5)
		T := limit(5, 30)
		rate := (float64(cp) + float64(cf*f)) / float64(T)
		q := fmt.Sprintf("A block replacement policy replaces all items every %d periods. Each block replacement costs %d and %d expected failures occur during a block at cost %d each. Compute the long-run average cost per period.", T, cp, f, cf)
		ex := fmt.Sprintf("Expected cost per block is %d + %d times %d = %d, so the cost rate is %d/%d = %.2f per period.", cp, cf, f, cp+cf*f, cp+cf*f, T, rate)
		return mkF2("block_replacement_cost_rate", kp, q, rate, ex, map[string]int{"cp": cp, "cf": cf, "f": f, "T": T}, "cost per period")
	case 2:
		H := limit(20, 200)
		T := limit(5, 30)
		ci := limit(10, 200)
		count := H / T
		total := count * ci
		q := fmt.Sprintf("An inspection policy checks equipment at times %d, %d and so on up to horizon %d. Each inspection costs %d. What is the total inspection cost over the horizon?", T, 2*T, H, ci)
		ex := fmt.Sprintf("The number of scheduled inspections is floor(%d/%d) = %d, so total cost is %d times %d = %d.", H, T, count, count, ci, total)
		return mkInt("inspection_total_cost", kp, q, total, ex, map[string]int{"H": H, "T": T, "ci": ci}, "cost")
	default:
		H := limit(20, 200)
		T := limit(5, 30)
		cp := limit(20, 300)
		count := H / T
		total := count * cp
		q := fmt.Sprintf("A block replacement schedule performs a preventive replacement every %d periods over a horizon of %d periods. Each preventive replacement costs %d. What is the total preventive replacement cost over the horizon?", T, H, cp)
		ex := fmt.Sprintf("There are floor(%d/%d) = %d preventive replacements, costing %d each, for total cost %d.", H, T, count, cp, total)
		return mkInt("block_preventive_total_cost", kp, q, total, ex, map[string]int{"H": H, "T": T, "cp": cp}, "cost")
	}
}

func genDESArchitecture(kp int) generator.Problem {
	switch kp {
	case 1:
		T := limit(10, 1000)
		d := limit(1, minInt(20, T))
		arrivals := T / d
		q := fmt.Sprintf("A discrete-event simulation schedules arrivals every %d time units, beginning with the first arrival at time %d. How many arrivals occur at times not exceeding simulation time %d?", d, d, T)
		ex := fmt.Sprintf("Arrivals occur at times %d, %d, %d and so on. The count not exceeding %d is floor(%d/%d) = %d.", d, 2*d, 3*d, T, T, d, arrivals)
		return mkInt("des_deterministic_arrivals", kp, q, arrivals, ex, map[string]int{"T": T, "d": d}, "arrivals")
	case 2:
		r1 := limit(1, 50)
		r2 := limit(1, 50)
		H := limit(1, 20)
		events := (r1 + r2) * H
		q := fmt.Sprintf("A discrete-event model merges two independent Poisson event streams with rates %d and %d events per hour over a horizon of %d hours. What is the expected total number of events?", r1, r2, H)
		ex := fmt.Sprintf("The merged stream has rate %d + %d = %d events per hour, so over %d hours the expected count is %d.", r1, r2, r1+r2, H, events)
		return mkInt("des_merged_event_count", kp, q, events, ex, map[string]int{"r1": r1, "r2": r2, "H": H}, "events")
	default:
		a1 := limit(0, 30)
		a2 := a1 + limit(0, 30)
		s := limit(1, 20)
		start2 := maxInt(a2, a1+s)
		finish2 := start2 + s
		q := fmt.Sprintf("A single-server discrete-event model serves customers first-come first-served. Customer 1 arrives at time %d, customer 2 arrives at time %d and each requires %d time units of service. At what time does customer 2 complete service?", a1, a2, s)
		ex := fmt.Sprintf("Customer 1 finishes at %d + %d = %d. Customer 2 starts at max(%d, %d) = %d and finishes at %d + %d = %d.", a1, s, a1+s, a2, a1+s, start2, start2, s, finish2)
		return mkInt("des_fcfs_completion_time", kp, q, finish2, ex, map[string]int{"a1": a1, "a2": a2, "s": s}, "time units")
	}
}

func genInverseTransform(kp int) generator.Problem {
	switch kp {
	case 1:
		u := limit(1, 99)
		lam := limit(1, 20)
		ctx := pickStr([]string{"interarrival time", "service time", "failure time", "repair time", "lead-time demand delay", "component lifetime"})
		x := -math.Log(float64(u)/100.0) / float64(lam)
		q := fmt.Sprintf("Inverse-transform sampling draws a uniform variate $U = %d/100$ to generate an exponential %s with rate %d. Compute the sample $X = -\\ln(U)/\\lambda$.", u, ctx, lam)
		ex := fmt.Sprintf("The transform gives $-\\ln(%d/100)/%d = %.4f$.", u, lam, x)
		return mkF4("invtransform_exponential", kp, q, x, ex, map[string]int{"u": u, "lam": lam}, "time")
	case 2:
		u := limit(1, 99)
		n := limit(2, 100)
		ctx := pickStr([]string{"discrete demand", "batch size", "order quantity", "claim count"})
		x := int(math.Ceil(float64(u) * float64(n) / 100.0))
		q := fmt.Sprintf("Inverse-transform sampling maps $U = %d/100$ to a %s uniform on the integers 1 through %d using $X = \\lceil U n \\rceil$. What integer value is generated?", u, ctx, n)
		ex := fmt.Sprintf("The product is %.2f, whose ceiling is %d.", float64(u)*float64(n)/100.0, x)
		return mkInt("invtransform_discrete_uniform", kp, q, x, ex, map[string]int{"u": u, "n": n}, "integer")
	default:
		p := limit(5, 95)
		r := limit(1, 20)
		ctx := pickStr([]string{"target region", "acceptance slab", "proposal envelope", "rejection sampler"})
		proposals := 100.0 * float64(r) / float64(p)
		q := fmt.Sprintf("An acceptance-rejection sampler accepts each proposal independently with probability %d percent and uses a %s that stops after %d acceptances. What is the expected number of proposals required?", p, ctx, r)
		ex := fmt.Sprintf("Each proposal succeeds with probability %d/100, so the expected count for %d successes is $%d/(%d/100) = %.2f$.", p, r, r, p, proposals)
		return mkF2("invtransform_expected_proposals", kp, q, proposals, ex, map[string]int{"p": p, "r": r}, "proposals")
	}
}

func genCRNAntithetic(kp int) generator.Problem {
	switch kp {
	case 1:
		v := limit(1, 100)
		m := limit(10, 90)
		rho := -float64(m) / 100.0
		variance := float64(v) * (1.0 + rho) / 2.0
		q := fmt.Sprintf("An antithetic pair averages two outcomes that each have variance %d and correlation -%d/100. Compute the variance of the pair average $(X_1+X_2)/2$.", v, m)
		ex := fmt.Sprintf("For the average of two correlated outcomes, $\\mathrm{Var}((X_1+X_2)/2) = (2v + 2v\\rho)/4 = v(1+\\rho)/2 = %d \\times (1 - %d/100)/2 = %.4f$.", v, m, variance)
		return mkF4("crn_antithetic_pair_variance", kp, q, variance, ex, map[string]int{"v": v, "m": m}, "variance")
	case 2:
		v := limit(1, 100)
		r := limit(10, 95)
		variance := 2.0 * float64(v) * (1.0 - float64(r)/100.0)
		q := fmt.Sprintf("Two response variables each have variance %d and are sampled with common random numbers so their correlation is %d/100. Compute the variance of their difference $X-Y$.", v, r)
		ex := fmt.Sprintf("$\\mathrm{Var}(X-Y) = 2v(1-\\rho) = 2 \\times %d \\times (1 - %d/100) = %.4f$. Common random numbers with positive correlation reduce difference variance relative to independent sampling.", v, r, variance)
		return mkF4("crn_difference_variance", kp, q, variance, ex, map[string]int{"v": v, "r": r}, "variance")
	default:
		v := limit(1, 100)
		m := limit(10, 90)
		N := limit(5, 100)
		se := math.Sqrt(float64(v) * (1.0 - float64(m)/100.0) / (2.0 * float64(N)))
		q := fmt.Sprintf("A simulation forms %d independent antithetic pairs. Each outcome has variance %d and the pair correlation is -%d/100. Compute the standard error of the antithetic sample mean.", N, v, m)
		ex := fmt.Sprintf("Each pair average has variance $v(1+\\rho)/2 = %d(1-%d/100)/2 = %.4f$. Averaging %d pairs gives variance %.4f and standard error %.4f.", v, m, float64(v)*(1.0-float64(m)/100.0)/2.0, N, float64(v)*(1.0-float64(m)/100.0)/(2.0*float64(N)), se)
		return mkF4("crn_antithetic_standard_error", kp, q, se, ex, map[string]int{"v": v, "m": m, "N": N}, "standard error")
	}
}

func genControlStratified(kp int) generator.Problem {
	switch kp {
	case 1:
		Ybar := limit(10, 200)
		b := limit(10, 120)
		muX := limit(1, 100)
		Xbar := limit(1, 100)
		adj := float64(Ybar) + float64(b)/100.0*(float64(muX)-float64(Xbar))
		q := fmt.Sprintf("A control-variate estimator has raw sample mean %d for the response, control mean %d and known control expectation %d. Using coefficient %d/100, compute the adjusted estimate $\\bar Y + \\beta(\\mu_X - \\bar X)$.", Ybar, Xbar, muX, b)
		ex := fmt.Sprintf("The adjustment is $(%d/100)(%d - %d) = %.2f$, giving adjusted estimate %d + %.2f = %.2f.", b, muX, Xbar, float64(b)/100.0*(float64(muX)-float64(Xbar)), Ybar, float64(b)/100.0*(float64(muX)-float64(Xbar)), adj)
		return mkF2("control_variate_adjusted_mean", kp, q, adj, ex, map[string]int{"Ybar": Ybar, "b": b, "muX": muX, "Xbar": Xbar}, "response")
	case 2:
		v := limit(10, 200)
		r := limit(10, 95)
		resVar := float64(v) * (1.0 - math.Pow(float64(r)/100.0, 2))
		q := fmt.Sprintf("A response has variance %d and correlates with a control variate at level %d/100. Using the exact optimal coefficient, compute the residual variance $v(1-\\rho^2)$.", v, r)
		ex := fmt.Sprintf("The residual variance is $%d \\times (1 - (%.2f)^2) = %.2f$.", v, float64(r)/100.0, resVar)
		return mkF2("control_variate_residual_variance", kp, q, resVar, ex, map[string]int{"v": v, "r": r}, "variance")
	default:
		v := limit(10, 200)
		K := limit(2, 20)
		ni := limit(2, 50)
		se := math.Sqrt(float64(v) / (float64(K) * float64(ni)))
		q := fmt.Sprintf("A stratified estimator splits a population into %d equal-probability strata and draws %d samples per stratum. Within every stratum the variance is %d. Compute the standard error of the stratified mean.", K, ni, v)
		ex := fmt.Sprintf("The stratified mean variance is $v/(K n_i) = %d/(%d \\times %d) = %.4f$, so the standard error is %.4f.", v, K, ni, float64(v)/(float64(K)*float64(ni)), se)
		return mkF4("stratified_standard_error", kp, q, se, ex, map[string]int{"v": v, "K": K, "ni": ni}, "standard error")
	}
}

func genSteadyStateSim(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 100)
		b := limit(4, 50)
		ctx := pickStr([]string{"batch-means run", "steady-state output analysis", "queue simulation", "inventory simulation", "reliability testbed", "production line model"})
		se := float64(s) / math.Sqrt(float64(b))
		q := fmt.Sprintf("A %s forms %d batch means whose sample standard deviation is %d. Compute the batch-means standard error $s/\\sqrt{b}$ of the overall mean.", ctx, b, s)
		ex := fmt.Sprintf("The standard error is %d / sqrt(%d) = %.4f.", s, b, se)
		return mkF4("steady_batch_means_se", kp, q, se, ex, map[string]int{"s": s, "b": b}, "mean")
	case 2:
		s := limit(1, 100)
		b := limit(4, 50)
		ctx := pickStr([]string{"steady-state queue estimate", "warm-up output mean", "batch-means estimate", "simulation throughput estimate", "average inventory estimate"})
		half := 1.96 * float64(s) / math.Sqrt(float64(b))
		q := fmt.Sprintf("A %s uses %d batches with batch-mean standard deviation %d. Compute the half-width $1.96 s/\\sqrt{b}$ of the approximate 95 percent confidence interval for the steady-state mean.", ctx, b, s)
		ex := fmt.Sprintf("The half-width is $1.96 \\times %d / \\sqrt{%d} = %.3f$.", s, b, half)
		return mkF3("steady_confidence_halfwidth", kp, q, half, ex, map[string]int{"s": s, "b": b}, "mean")
	default:
		B := limit(10, 200)
		rho := limit(30, 90)
		w := limit(1, 5)
		remaining := float64(B) * math.Pow(float64(rho)/100.0, float64(w))
		q := fmt.Sprintf("A simulation starts with initial transient bias %d. Each warm-up period reduces the remaining bias by a factor %d/100. What bias remains after %d warm-up periods?", B, rho, w)
		ex := fmt.Sprintf("Geometric decay leaves $%d \\times (%.2f)^{%d} = %.4f$.", B, float64(rho)/100.0, w, remaining)
		return mkF4("steady_warmup_bias_decay", kp, q, remaining, ex, map[string]int{"B": B, "rho": rho, "w": w}, "bias")
	}
}
