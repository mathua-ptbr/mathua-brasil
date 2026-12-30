package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func mdpDPConcepts() []orGen {
	return []orGen{
		{id: "or.mdp.finite_dp", label: "Finite-horizon dynamic programming and Bellman recursion", gen: genFiniteDP},
		{id: "or.mdp.discounted_mdp", label: "Infinite-horizon discounted Markov decision processes", gen: genDiscountedMDP},
		{id: "or.mdp.value_iteration", label: "Value iteration and contraction error bounds", gen: genValueIteration},
		{id: "or.mdp.policy_iteration", label: "Policy evaluation and Howard policy iteration", gen: genPolicyIteration},
		{id: "or.mdp.lp_mdp", label: "Linear programming formulation of discounted MDPs", gen: genLPMDP},
		{id: "or.mdp.average_reward", label: "Average-reward MDPs and relative value iteration", gen: genAverageReward},
		{id: "or.mdp.optimal_stopping", label: "Optimal stopping and the secretary problem", gen: genOptimalStopping},
		{id: "or.mdp.multi_armed_bandits", label: "Multi-armed bandits and regret lower bounds", gen: genBandits},
		{id: "or.mdp.gittins_ucb", label: "Gittins index and upper confidence bound algorithms", gen: genGittinsUCB},
		{id: "or.mdp.approximate_dp", label: "Approximate dynamic programming and curse of dimensionality", gen: genApproximateDP},
	}
}

func genFiniteDP(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 50)
		v1 := limit(0, 100)
		r2 := limit(1, 50)
		v2 := limit(0, 100)
		best := maxInt(r1+v1, r2+v2)
		q := fmt.Sprintf("At a finite-horizon dynamic programming state, action A yields immediate reward %d and continuation value %d, while action B yields immediate reward %d and continuation value %d. By the Bellman recursion, what is the optimal value?", r1, v1, r2, v2)
		ex := fmt.Sprintf("Action A has value %d + %d = %d and action B has value %d + %d = %d. The Bellman maximum is %d.", r1, v1, r1+v1, r2, v2, r2+v2, best)
		return mkInt("fdp_max_two_actions", kp, q, best, ex, map[string]int{"r1": r1, "v1": v1, "r2": r2, "v2": v2}, "reward")
	case 2:
		p := limit(10, 90)
		r := limit(0, 50)
		V1 := limit(0, 100)
		V2 := limit(0, 100)
		val := float64(r) + float64(p)*float64(V1)/100.0 + float64(100-p)*float64(V2)/100.0
		q := fmt.Sprintf("A finite-horizon Bellman backup receives immediate reward %d. With probability %d percent the next state has continuation value %d and otherwise the continuation value is %d. Compute the expected backup value.", r, p, V1, V2)
		ex := fmt.Sprintf("The expectation is %d + (%d/100) times %d + (%d/100) times %d = %.2f.", r, p, V1, 100-p, V2, val)
		return mkF2("fdp_expectation_backup", kp, q, val, ex, map[string]int{"r": r, "p": p, "V1": V1, "V2": V2}, "reward")
	default:
		r := limit(10, 100)
		T := limit(1, 10)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := float64(r) * (1.0 - math.Pow(beta, float64(T))) / (1.0 - beta)
		q := fmt.Sprintf("A finite-horizon problem earns constant reward %d per period for %d periods, with discount factor %d/100 per period. Compute the discounted present value $r(1-\\beta^T)/(1-\\beta)$.", r, T, b)
		ex := fmt.Sprintf("With $\\beta = %d/100 = %.2f$ and T = %d, the geometric sum is %d times (1 - %.2f^%d)/(1 - %.2f) = %.2f.", b, beta, T, r, beta, T, beta, val)
		return mkF2("fdp_finite_geometric", kp, q, val, ex, map[string]int{"r": r, "T": T, "b": b}, "reward")
	}
}

func genDiscountedMDP(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := (float64(r1) + beta*float64(r2)) / (1.0 - beta*beta)
		q := fmt.Sprintf("A stationary discounted policy alternates between reward %d in state 1 and reward %d in state 2, returning to state 1 after state 2. The discount factor is %d/100. Compute the value of state 1, $V_1 = (r_1 + \\beta r_2)/(1-\\beta^2)$.", r1, r2, b)
		ex := fmt.Sprintf("Writing $V_1 = r_1 + \\beta r_2 + \\beta^2 V_1$ with $\\beta = %.2f$ gives $V_1 = (%d + %.2f \\times %d)/(1 - %.2f^2) = %.2f$.", beta, r1, beta, r2, beta, val)
		return mkF2("dmdp_alternating_value", kp, q, val, ex, map[string]int{"r1": r1, "r2": r2, "b": b}, "reward")
	case 2:
		r1 := limit(1, 100)
		V1 := limit(0, 200)
		r2 := limit(1, 100)
		V2 := limit(0, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		q1 := float64(r1) + beta*float64(V1)
		q2 := float64(r2) + beta*float64(V2)
		best := math.Max(q1, q2)
		q := fmt.Sprintf("In a discounted MDP backup, action A gives reward %d and transitions to a state with value %d, while action B gives reward %d and transitions to a state with value %d. The discount factor is %d/100. Compute the Bellman optimality value $\\max_a [r(s,a) + \\beta V(s')]$.", r1, V1, r2, V2, b)
		ex := fmt.Sprintf("Action A gives %.2f + %.2f times %.0f = %.2f and action B gives %.2f + %.2f times %.0f = %.2f. The maximum is %.2f.", float64(r1), beta, float64(V1), q1, float64(r2), beta, float64(V2), q2, best)
		return mkF2("dmdp_bellman_max", kp, q, best, ex, map[string]int{"r1": r1, "V1": V1, "r2": r2, "V2": V2, "b": b}, "reward")
	default:
		r := limit(100, 2000)
		b := limit(5, 50)
		T := limit(1, 8)
		beta := float64(100-b) / 100.0
		val := float64(r) * math.Pow(beta, float64(T))
		q := fmt.Sprintf("A cash flow of %d is received in %d periods. With per-period discount rate %d percent, so $\\beta = (100-%d)/100$, compute its present discounted value.", r, T, b, b)
		ex := fmt.Sprintf("The discount factor is %.2f. Present value is %d times %.2f^%d = %.2f.", beta, r, beta, T, val)
		return mkF2("dmdp_discounted_cashflow", kp, q, val, ex, map[string]int{"r": r, "b": b, "T": T}, "value")
	}
}

func genValueIteration(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(20, 80)
		k := limit(1, 10)
		delta := limit(1, 20)
		beta := float64(b) / 100.0
		bound := math.Pow(beta, float64(k)) / (1.0 - beta) * float64(delta)
		q := fmt.Sprintf("Value iteration for a discounted MDP has discount factor %d/100, initial Bellman residual %d and has completed %d iterations. Using the residual error bound, compute $\\beta^k \\delta / (1-\\beta)$.", b, delta, k)
		ex := fmt.Sprintf("The contraction factor is %.2f^%d = %.4f. Multiplying by residual %d and dividing by 1 - %.2f gives %.4f.", beta, k, math.Pow(beta, float64(k)), delta, beta, bound)
		return mkF4("vi_error_residual_bound", kp, q, bound, ex, map[string]int{"b": b, "k": k, "delta": delta}, "value error")
	case 2:
		b := limit(20, 80)
		k := limit(1, 10)
		D := limit(1, 100)
		beta := float64(b) / 100.0
		bound := math.Pow(beta, float64(k)) * float64(D)
		q := fmt.Sprintf("Two value vectors differ by at most %d in sup norm. After %d Bellman operator applications with discount factor %d/100, what is the contraction upper bound $\\beta^k D$ on their new difference?", D, k, b)
		ex := fmt.Sprintf("The Bellman operator is a $\\beta$-contraction, so the difference is at most %.2f^%d times %d = %.4f.", beta, k, D, bound)
		return mkF4("vi_contraction_bound", kp, q, bound, ex, map[string]int{"b": b, "k": k, "D": D}, "value error")
	default:
		var b, delta, epsMilli, iters int
		for {
			b = limit(30, 85)
			delta = limit(1, 20)
			epsMilli = limit(10, 300)
			beta := float64(b) / 100.0
			eps := float64(epsMilli) / 1000.0
			ratio := eps * (1.0 - beta) / float64(delta)
			if ratio > 0 && ratio < 1 {
				iters = int(math.Ceil(math.Log(ratio) / math.Log(beta)))
				break
			}
		}
		if iters < 1 {
			iters = 1
		}
		q := fmt.Sprintf("Value iteration starts with Bellman residual %d and discount factor %d/100. How many iterations are needed so that the residual error bound $\\beta^k \\delta/(1-\\beta)$ is at most %.3f?", delta, b, float64(epsMilli)/1000.0)
		ex := fmt.Sprintf("Solve $(%d/100)^k \\times %d / (1 - %d/100) \\le %.3f$. Taking logs gives $k \\ge \\ln(\\epsilon(1-\\beta)/\\delta)/\\ln(\\beta) = %.4f$, so the smallest integer is %d.", b, delta, b, float64(epsMilli)/1000.0, math.Log(float64(epsMilli)/1000.0*(1.0-float64(b)/100.0)/float64(delta))/math.Log(float64(b)/100.0), iters)
		return mkInt("vi_iterations_to_tolerance", kp, q, iters, ex, map[string]int{"b": b, "delta": delta, "epsMilli": epsMilli}, "iterations")
	}
}

func genPolicyIteration(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(10, 100)
		b := limit(10, 90)
		pStay := limit(10, 90)
		beta := float64(b) / 100.0
		p := float64(pStay) / 100.0
		val := float64(r) / (1.0 - beta*p)
		q := fmt.Sprintf("Policy evaluation for a one-state discounted MDP has immediate reward %d, discount factor %d/100 and self-loop probability %d percent. Solve the linear equation $V = r + \\beta p V$ for $V$.", r, b, pStay)
		ex := fmt.Sprintf("Rearranging gives $V = r/(1 - \\beta p) = %d/(1 - %.2f \\times %.2f) = %.2f$.", r, beta, p, val)
		return mkF2("pi_policy_evaluation_loop", kp, q, val, ex, map[string]int{"r": r, "b": b, "pStay": pStay}, "value")
	case 2:
		r1 := limit(1, 100)
		V1 := limit(0, 200)
		r2 := limit(1, 100)
		V2 := limit(0, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		adv := (float64(r1) + beta*float64(V1)) - (float64(r2) + beta*float64(V2))
		q := fmt.Sprintf("In a policy-improvement step, action A has reward %d and next-state value %d, while action B has reward %d and next-state value %d. With discount factor %d/100, compute the advantage of A over B.", r1, V1, r2, V2, b)
		ex := fmt.Sprintf("Action values are %.2f and %.2f, so the advantage of A over B is %.2f.", float64(r1)+beta*float64(V1), float64(r2)+beta*float64(V2), adv)
		return mkF2("pi_advantage_comparison", kp, q, adv, ex, map[string]int{"r1": r1, "V1": V1, "r2": r2, "V2": V2, "b": b}, "reward")
	default:
		A := limit(2, 8)
		S := limit(2, 17)
		ctx := pickStr([]string{"robot controller", "pricing policy", "maintenance scheduler", "routing policy", "inventory controller", "machine replacement", "call routing", "energy dispatch", "treatment plan", "advertising policy"})
		count := powInt(A, S)
		q := fmt.Sprintf("A finite discounted MDP has %d states and %d actions available in every state, with a %s driven by a stationary deterministic policy. How many deterministic stationary policies exist?", S, A, ctx)
		ex := fmt.Sprintf("Each of the %d states independently chooses one of %d actions, giving %d^%d = %d policies.", S, A, A, S, count)
		return mkInt("pi_policy_count", kp, q, count, ex, map[string]int{"A": A, "S": S}, "policies")
	}
}

func genLPMDP(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 25)
		m := limit(2, 10)
		ctx := pickStr([]string{"MDP", "stochastic control model", "Markov decision model", "dynamic decision model", "sequential decision model", "reinforcement learning environment", "optimal control model", "policy design problem"})
		constraints := n * m
		q := fmt.Sprintf("A discounted %s has %d states and %d actions per state. In the primal Bellman linear program minimizing $\\sum_s V(s)$, one inequality $V(s) \\ge r(s,a) + \\beta\\sum_{s'}P(s'|s,a)V(s')$ is written for every state-action pair. How many constraints are there?", ctx, n, m)
		ex := fmt.Sprintf("Each of the %d states pairs with each of the %d actions, giving %d times %d = %d Bellman constraints.", n, m, n, m, constraints)
		return mkInt("lpmdp_constraint_count", kp, q, constraints, ex, map[string]int{"n": n, "m": m}, "constraints")
	case 2:
		V := limit(50, 150)
		r := limit(1, 50)
		Vnext := limit(0, 100)
		b := limit(10, 90)
		slack := float64(V) - (float64(r) + float64(b)*float64(Vnext)/100.0)
		q := fmt.Sprintf("A candidate value function gives state value %d. For an action with immediate reward %d and next-state value %d, the Bellman inequality requires $V(s) \\ge r + \\beta V(s')$ with discount factor %d/100. Compute the slack $V(s) - r - \\beta V(s')$.", V, r, Vnext, b)
		ex := fmt.Sprintf("The right-hand side is %d + %.2f times %d = %.2f, so the slack is %d - %.2f = %.2f.", r, float64(b)/100.0, Vnext, float64(r)+float64(b)*float64(Vnext)/100.0, V, float64(r)+float64(b)*float64(Vnext)/100.0, slack)
		return mkF2("lpmdp_bellman_slack", kp, q, slack, ex, map[string]int{"V": V, "r": r, "Vnext": Vnext, "b": b}, "value")
	default:
		r := limit(10, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := float64(r) / (1.0 - beta)
		q := fmt.Sprintf("A stationary policy in a discounted MDP earns constant reward %d every period forever. The dual occupancy linear program sums discounted expected rewards at discount factor %d/100. Compute the total discounted reward $r/(1-\\beta)$.", r, b)
		ex := fmt.Sprintf("The geometric series sums to %d/(1 - %.2f) = %d/(%.2f) = %.2f.", r, beta, r, 1.0-beta, val)
		return mkF2("lpmdp_dual_total_reward", kp, q, val, ex, map[string]int{"r": r, "b": b}, "reward")
	}
}

func genAverageReward(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		r3 := limit(1, 100)
		g := float64(r1+r2+r3) / 3.0
		q := fmt.Sprintf("A deterministic average-reward policy follows a three-state cycle with rewards %d, %d and %d per visit. Compute its long-run average reward per period.", r1, r2, r3)
		ex := fmt.Sprintf("Over one cycle the policy earns %d + %d + %d = %d across 3 periods, so the average reward is %.2f.", r1, r2, r3, r1+r2+r3, g)
		return mkF2("avg_reward_cycle_mean", kp, q, g, ex, map[string]int{"r1": r1, "r2": r2, "r3": r3}, "reward per period")
	case 2:
		h1 := limit(0, 100)
		h2 := limit(0, 100)
		h3 := limit(0, 100)
		span := maxInt(h1, maxInt(h2, h3)) - minInt(h1, minInt(h2, h3))
		q := fmt.Sprintf("Relative value iteration produces the relative value vector (%d, %d, %d). Compute its span $\\max_i h(i) - \\min_i h(i)$, which is used to test convergence.", h1, h2, h3)
		ex := fmt.Sprintf("The maximum is %d and the minimum is %d, so the span is %d.", maxInt(h1, maxInt(h2, h3)), minInt(h1, minInt(h2, h3)), span)
		return mkInt("avg_reward_relative_span", kp, q, span, ex, map[string]int{"h1": h1, "h2": h2, "h3": h3}, "value")
	default:
		p := limit(10, 90)
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		g := (float64(p)/100.0)*float64(r1) + (1.0-float64(p)/100.0)*float64(r2)
		q := fmt.Sprintf("A two-state average-reward chain spends %d percent of its stationary time in state 1 and the rest in state 2. State rewards are %d and %d. Compute the long-run average reward.", p, r1, r2)
		ex := fmt.Sprintf("Weighting rewards by stationary probabilities gives (%d/100) times %d + (%d/100) times %d = %.2f.", p, r1, 100-p, r2, g)
		return mkF2("avg_reward_stationary_weighted", kp, q, g, ex, map[string]int{"p": p, "r1": r1, "r2": r2}, "reward per period")
	}
}

func secretaryP(n, r int) float64 {
	sum := 0.0
	for j := r; j <= n-1; j++ {
		sum += 1.0 / float64(j)
	}
	return float64(r) / float64(n) * sum
}

func genOptimalStopping(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(10, 80)
		r := limit(1, n-1)
		p := secretaryP(n, r)
		q := fmt.Sprintf("In a secretary problem with %d applicants, the policy rejects the first %d applicants and then accepts the next record. What is the probability of selecting the best applicant?", n, r)
		ex := fmt.Sprintf("The best applicant must lie after position %d and be the best among the first j for its position j. Summing gives $(%d/%d)\\sum_{j=%d}^{%d} 1/j = %.4f$.", r, r, n, r, n-1, p)
		return mkF4("optimal_stop_fixed_threshold", kp, q, p, ex, map[string]int{"n": n, "r": r}, "probability")
	case 2:
		n := limit(5, 60)
		bestR := 1
		bestP := -1.0
		for r := 1; r < n; r++ {
			p := secretaryP(n, r)
			if p > bestP+1e-15 {
				bestP = p
				bestR = r
			}
		}
		ctx := pickStr([]string{"hiring committee", "satellite mission", "scholarship panel", "research search", "tournament scouting", "acquisition pipeline", "residency selection", "engineering interview", "investment screening", "procurement review", "design competition", "audit sampling"})
		q := fmt.Sprintf("For a secretary problem with %d applicants, the %s wants to reject an initial block of r applicants and then select the first record. Compute the integer cutoff r in {1,...,n-1} that maximizes the probability of selecting the best applicant.", n, ctx)
		ex := fmt.Sprintf("Evaluating $(r/%d)\\sum_{j=r}^{%d} 1/j$ for every integer cutoff r gives the maximum at r = %d with probability %.4f.", n, n-1, bestR, bestP)
		return mkInt("optimal_stop_best_cutoff", kp, q, bestR, ex, map[string]int{"n": n}, "cutoff")
	default:
		v := limit(1, 100)
		a := limit(1, 100)
		b := limit(1, 100)
		c := limit(1, 100)
		cont := float64(a+b+c) / 3.0
		val := math.Max(float64(v), cont)
		q := fmt.Sprintf("In a two-stage optimal-stopping problem a current offer is %d. If the decision maker continues, the final offer is equally likely to be %d, %d or %d. By backward induction, what is the optimal expected payoff?", v, a, b, c)
		ex := fmt.Sprintf("The continuation value is (%d + %d + %d)/3 = %.2f. Comparing with the current offer %d gives max(%d, %.2f) = %.2f.", a, b, c, cont, v, v, cont, val)
		return mkF2("optimal_stop_two_stage", kp, q, val, ex, map[string]int{"v": v, "a": a, "b": b, "c": c}, "payoff")
	}
}

func genBandits(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(5, 95)
		q := limit(5, 95)
		for p == q {
			q = limit(5, 95)
		}
		pf := float64(p) / 100.0
		qf := float64(q) / 100.0
		kl := pf*math.Log(pf/qf) + (1.0-pf)*math.Log((1.0-pf)/(1.0-qf))
		qtext := fmt.Sprintf("A bandit analysis compares two Bernoulli arms with success probabilities %d percent and %d percent. Compute the Kullback-Leibler divergence $D_{\\mathrm{KL}}(p\\|q)$ in nats.", p, q)
		ex := fmt.Sprintf("$D_{\\mathrm{KL}}(p\\|q) = %.2f\\ln(%.2f/%.2f) + %.2f\\ln(%.2f/%.2f) = %.4f$ nats.", pf, pf, qf, 1.0-pf, 1.0-pf, 1.0-qf, kl)
		return mkF4("bandit_kl_divergence", kp, qtext, kl, ex, map[string]int{"p": p, "q": q}, "nats")
	case 2:
		T := limit(100, 1000)
		n1 := limit(1, T-1)
		d1 := limit(1, 10)
		d2 := limit(1, 10)
		regret := n1*d1 + (T-n1)*d2
		q := fmt.Sprintf("A two-armed bandit is pulled %d times in total. The first arm is pulled %d times and loses %d reward per pull relative to optimal; the second arm is pulled the remaining times and loses %d per pull. What is the cumulative regret?", T, n1, d1, d2)
		ex := fmt.Sprintf("Regret is %d times %d plus (%d - %d) times %d = %d.", n1, d1, T, n1, d2, regret)
		return mkInt("bandit_cumulative_regret", kp, q, regret, ex, map[string]int{"T": T, "n1": n1, "d1": d1, "d2": d2}, "regret")
	default:
		T := limit(20, 1000)
		n := limit(1, minInt(50, T))
		bonus := math.Sqrt(2.0 * math.Log(float64(T)) / float64(n))
		q := fmt.Sprintf("A UCB1 bandit has played an arm %d times after a total horizon of %d pulls. Compute its exploration bonus $\\sqrt{2\\ln T/n}$.", n, T)
		ex := fmt.Sprintf("The bonus is $\\sqrt{2\\ln(%d)/%d} = \\sqrt{%.4f} = %.4f$.", T, n, 2.0*math.Log(float64(T))/float64(n), bonus)
		return mkF4("bandit_ucb1_bonus", kp, q, bonus, ex, map[string]int{"T": T, "n": n}, "reward")
	}
}

func genGittinsUCB(kp int) generator.Problem {
	switch kp {
	case 1:
		T := limit(20, 1000)
		n := limit(1, minInt(60, T))
		s := limit(0, n)
		score := float64(s)/float64(n) + math.Sqrt(2.0*math.Log(float64(T))/float64(n))
		q := fmt.Sprintf("An arm has %d successes in %d pulls at total horizon %d. Compute its UCB1 index $s/n + \\sqrt{2\\ln T/n}$.", s, n, T)
		ex := fmt.Sprintf("The empirical mean is %d/%d = %.4f and the exploration bonus is %.4f, giving index %.4f.", s, n, float64(s)/float64(n), math.Sqrt(2.0*math.Log(float64(T))/float64(n)), score)
		return mkF4("gittins_ucb_index", kp, q, score, ex, map[string]int{"s": s, "n": n, "T": T}, "index")
	case 2:
		r0 := limit(1, 100)
		r1 := limit(1, 100)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		avg := (float64(r0) + beta*float64(r1)) / (1.0 + beta)
		idx := math.Max(float64(r0), avg)
		q := fmt.Sprintf("A two-period deterministic reward stream pays %d now and %d next period. With discount factor %d/100, compute the Gittins index $\\max(r_0, (r_0 + \\beta r_1)/(1+\\beta))$.", r0, r1, b)
		ex := fmt.Sprintf("Stopping after one period gives %d; continuing gives (%d + %.2f times %d)/(1 + %.2f) = %.2f. The Gittins index is %.2f.", r0, r0, beta, r1, beta, avg, idx)
		return mkF2("gittins_two_period_index", kp, q, idx, ex, map[string]int{"r0": r0, "r1": r1, "b": b}, "index")
	default:
		T := limit(20, 1000)
		n1 := limit(1, minInt(40, T))
		n2 := limit(1, minInt(40, T))
		m1 := limit(0, 100)
		m2 := limit(0, 100)
		score1 := float64(m1) + math.Sqrt(2.0*math.Log(float64(T))/float64(n1))
		score2 := float64(m2) + math.Sqrt(2.0*math.Log(float64(T))/float64(n2))
		diff := score1 - score2
		q := fmt.Sprintf("Two arms have empirical means %d and %d with pull counts %d and %d at horizon %d. Compute the UCB1 score difference $m_1 + \\sqrt{2\\ln T/n_1} - (m_2 + \\sqrt{2\\ln T/n_2})$.", m1, m2, n1, n2, T)
		ex := fmt.Sprintf("Arm 1 has index %.4f and arm 2 has index %.4f, so the difference is %.4f.", score1, score2, diff)
		return mkF4("gittins_ucb_difference", kp, q, diff, ex, map[string]int{"m1": m1, "m2": m2, "n1": n1, "n2": n2, "T": T}, "index")
	}
}

func genApproximateDP(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(2, 8)
		k := limit(2, 15)
		ctx := pickStr([]string{"state aggregation grid", "dynamic program table", "feature grid", "resource allocation model", "routing state space", "inventory control model", "energy dispatch model", "network control model", "scheduling state space", "marketing response model"})
		states := powInt(m, k)
		q := fmt.Sprintf("An approximate dynamic programming model discretizes a %s with %d state variables, each taking %d possible values. How many joint states does the full table contain?", ctx, k, m)
		ex := fmt.Sprintf("Each of %d state variables has %d choices, so the full state space has %d^%d = %d states.", k, m, m, k, states)
		return mkInt("adp_state_space_size", kp, q, states, ex, map[string]int{"m": m, "k": k}, "states")
	case 2:
		n := limit(2, 20)
		d := limit(2, 6)
		ctx := pickStr([]string{"value-function approximation", "response surface model", "policy approximation", "resource value model", "cost-to-go model", "feature dictionary", "surrogate policy", "basis expansion"})
		basis := chooseInt(n+d, d)
		q := fmt.Sprintf("An approximate dynamic programming %s uses all monomials in %d state variables of total degree at most %d. How many basis functions are there?", ctx, n, d)
		ex := fmt.Sprintf("The number of monomials of degree at most %d in %d variables is C(%d + %d, %d) = %d.", d, n, n, d, d, basis)
		return mkInt("adp_polynomial_basis_count", kp, q, basis, ex, map[string]int{"n": n, "d": d}, "basis functions")
	default:
		s := limit(5, 50)
		M := limit(4, 100)
		se := float64(s) / math.Sqrt(float64(M))
		q := fmt.Sprintf("An approximate value estimate averages %d independent Monte Carlo samples whose sample standard deviation is %d. Compute the standard error $s/\\sqrt{M}$.", M, s)
		ex := fmt.Sprintf("The standard error is %d / sqrt(%d) = %.3f.", s, M, se)
		return mkF3("adp_monte_carlo_standard_error", kp, q, se, ex, map[string]int{"s": s, "M": M}, "value")
	}
}
