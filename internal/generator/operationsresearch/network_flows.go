package operationsresearch

import (
	"fmt"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func networkFlowConcepts() []orGen {
	return []orGen{
		{id: "or.net.min_cost_flow", label: "Minimum-cost network flow and total unimodularity", gen: genMinCostFlow},
		{id: "or.net.network_simplex", label: "Spanning-tree bases and network simplex", gen: genNetworkSimplex},
		{id: "or.net.transportation_assign", label: "Transportation and assignment problems", gen: genTransportationAssign},
		{id: "or.net.multicommodity", label: "Multi-commodity flow and LP relaxations", gen: genMulticommodity},
		{id: "or.net.cpm_scheduling", label: "Critical path method and activity slack", gen: genCPMScheduling},
		{id: "or.net.pert_uncertainty", label: "PERT stochastic project scheduling", gen: genPERTUncertainty},
		{id: "or.net.time_cost_crashing", label: "Project crashing and time-cost tradeoffs", gen: genTimeCostCrashing},
		{id: "or.net.facility_location", label: "Uncapacitated and capacitated facility location", gen: genFacilityLocation},
		{id: "or.net.tsp_vrp", label: "Traveling salesman and vehicle routing formulations", gen: genTSPVRP},
		{id: "or.net.steiner_network_design", label: "Fixed-charge network design and cut inequalities", gen: genSteinerDesign},
	}
}

func genMinCostFlow(kp int) generator.Problem {
	switch kp {
	case 1:
		cA := limit(1, 20)
		cB := cA + limit(1, 20)
		uA := limit(5, 30)
		uB := limit(5, 30)
		F := limit(1, uA+uB)
		cost := 0
		if F <= uA {
			cost = cA * F
		} else {
			cost = cA*uA + cB*(F-uA)
		}
		q := fmt.Sprintf("A minimum-cost flow instance must send $F = %d$ units from source to sink across two parallel arcs. Arc A has capacity %d and unit cost %d, while arc B has capacity %d and unit cost %d. What is the minimum total routing cost?", F, uA, cA, uB, cB)
		ex := fmt.Sprintf("Arc A is cheaper (%d < %d), so fill it first. Sending %d units costs %d times %d plus %d times %d = %d when Arc A is exhausted and %d when all units fit on Arc A.", cA, cB, F, cA, minInt(F, uA), cB, maxInt(F-uA, 0), cost, cost)
		return mkInt("mcf_parallel_arc_cost", kp, q, cost, ex, map[string]int{"F": F, "uA": uA, "cA": cA, "uB": uB, "cB": cB}, "cost")
	case 2:
		c := limit(1, 60)
		piU := limit(-20, 20)
		piV := limit(-20, 20)
		rc := c + piU - piV
		q := fmt.Sprintf("In the network simplex method, an arc from node $u$ to node $v$ has unit cost %d. The current node potentials are $\\pi_u = %d$ and $\\pi_v = %d$. Compute the reduced cost $c_{uv} + \\pi_u - \\pi_v$ of this arc.", c, piU, piV)
		ex := fmt.Sprintf("Substitute the data: %d + (%d) - (%d) = %d. A negative reduced cost would make the arc an improving candidate for entering the basis.", c, piU, piV, rc)
		return mkInt("mcf_reduced_cost", kp, q, rc, ex, map[string]int{"c": c, "piU": piU, "piV": piV}, "reduced cost")
	default:
		outflow := limit(5, 50)
		demand := limit(5, 40)
		inflow := limit(1, outflow+demand-1)
		supply := outflow + demand - inflow
		q := fmt.Sprintf("At a transshipment node of a minimum-cost flow network, the current flow enters with %d units, leaves with %d units and satisfies local demand %d. Using the flow-conservation balance, how many external units must be supplied to the node?", inflow, outflow, demand)
		ex := fmt.Sprintf("Conservation requires inflow + external supply = outflow + demand, so external supply is %d + %d - %d = %d. Integer supplies and demands keep the node-arc constraint matrix integral under total unimodularity.", outflow, demand, inflow, supply)
		return mkInt("mcf_node_supply", kp, q, supply, ex, map[string]int{"inflow": inflow, "outflow": outflow, "demand": demand}, "units")
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func genNetworkSimplex(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 20)
		extra := limit(1, 15)
		m := n - 1 + extra
		k := limit(0, extra)
		nonbasic := m - (n - 1) - k
		q := fmt.Sprintf("A connected network has %d nodes and %d arcs. A network simplex spanning-tree basis has %d tree arcs and %d of the nonbasic arcs are currently fixed at their upper bounds. How many nonbasic arcs remain at their lower bounds?", n, m, n-1, k)
		ex := fmt.Sprintf("A spanning tree on %d nodes uses %d arcs, leaving %d - %d = %d nonbasic arcs. Of those, %d are at upper bounds, so %d - %d = %d remain at lower bounds.", n, n-1, m, n-1, m-(n-1), k, m-(n-1), k, nonbasic)
		return mkInt("nsimplex_nonbasic_lower", kp, q, nonbasic, ex, map[string]int{"n": n, "m": m, "k": k}, "arcs")
	case 2:
		cEnter := limit(2, 50)
		cLeave := limit(1, 40)
		theta := limit(1, 20)
		delta := theta * (cEnter - cLeave)
		q := fmt.Sprintf("A network simplex pivot pushes %d units of flow around a fundamental cycle. The entering arc has unit cost %d and the reverse of the leaving arc has unit cost %d. Compute the change in total objective cost after the pivot.", theta, cEnter, cLeave)
		ex := fmt.Sprintf("Each unit shifted on the cycle changes cost by %d - %d = %d, so the total change is %d times %d = %d. A negative value is an improving pivot.", cEnter, cLeave, cEnter-cLeave, theta, cEnter-cLeave, delta)
		return mkInt("nsimplex_pivot_delta", kp, q, delta, ex, map[string]int{"theta": theta, "cEnter": cEnter, "cLeave": cLeave}, "cost")
	default:
		F := limit(1, 20)
		c1 := limit(1, 30)
		c2 := limit(1, 30)
		c3 := limit(1, 30)
		cost := F * (c1 + c2 + c3)
		q := fmt.Sprintf("In a spanning-tree basis, the unique tree path from source to sink traverses three arcs with unit costs %d, %d and %d. The path carries %d units of flow. What is the total cost of this path flow?", c1, c2, c3, F)
		ex := fmt.Sprintf("The path unit cost is %d + %d + %d = %d and multiplying by the flow %d gives %d.", c1, c2, c3, c1+c2+c3, F, cost)
		return mkInt("nsimplex_tree_path_cost", kp, q, cost, ex, map[string]int{"F": F, "c1": c1, "c2": c2, "c3": c3}, "cost")
	}
}

func genTransportationAssign(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(2, 60)
		n := limit(2, 60)
		basic := m + n - 1
		q := fmt.Sprintf("A balanced transportation problem has %d supply sources and %d demand destinations. How many basic cells does a nondegenerate basic feasible solution have in the transportation tableau?", m, n)
		ex := fmt.Sprintf("A transportation basis spans the %d + %d node rows and columns, so it has %d + %d - 1 = %d basic cells.", m, n, m, n, basic)
		return mkInt("transport_basic_cells", kp, q, basic, ex, map[string]int{"m": m, "n": n}, "cells")
	case 2:
		n := limit(6, 45)
		k := limit(2, 5)
		assign := 1
		for i := 0; i < k; i++ {
			assign *= n - i
		}
		noun := pickStr([]string{"workers", "inspectors", "crews", "analysts", "technicians"})
		task := pickStr([]string{"jobs", "sites", "projects", "machines", "routes"})
		q := fmt.Sprintf("An assignment model must place %d distinct %s into %d distinct %s, with at most one item assigned to each slot. How many injective assignments are possible?", k, noun, n, task)
		ex := fmt.Sprintf("The first item has %d choices and the second has %d. Continuing for %d factors gives the falling factorial %d times %d and so on = %d.", n, n-1, k, n, n-1, assign)
		return mkInt("assign_injections", kp, q, assign, ex, map[string]int{"n": n, "k": k}, "assignments")
	default:
		s1 := limit(5, 50)
		s2 := limit(5, 50)
		d := limit(5, s1+s2-1)
		dummy := s1 + s2 - d
		q := fmt.Sprintf("A transportation problem has two sources with supplies %d and %d and total destination demand %d. To balance the tableau, how much demand must a dummy destination absorb?", s1, s2, d)
		ex := fmt.Sprintf("Total supply is %d + %d = %d, which exceeds demand %d by %d. The dummy destination receives exactly %d units.", s1, s2, s1+s2, d, dummy, dummy)
		return mkInt("transport_dummy_demand", kp, q, dummy, ex, map[string]int{"s1": s1, "s2": s2, "d": d}, "units")
	}
}

func genMulticommodity(kp int) generator.Problem {
	switch kp {
	case 1:
		d1 := limit(1, 50)
		d2 := limit(1, 50)
		C := limit(1, 120)
		best := minInt(d1+d2, C)
		q := fmt.Sprintf("Two commodities require %d and %d units of flow through a shared arc whose capacity is %d. In the linear relaxation of the multi-commodity flow formulation, what is the maximum total flow that the shared arc can carry?", d1, d2, C)
		ex := fmt.Sprintf("Total demand is %d + %d = %d and the shared capacity is %d, so the shared-arc flow cannot exceed min(%d, %d) = %d.", d1, d2, d1+d2, C, d1+d2, C, best)
		return mkInt("mcf_shared_arc_cap", kp, q, best, ex, map[string]int{"d1": d1, "d2": d2, "C": C}, "units")
	case 2:
		inflow := limit(5, 50)
		supply := limit(5, 30)
		demand := limit(1, inflow+supply-1)
		outflow := inflow + supply - demand
		q := fmt.Sprintf("For commodity $k$ at a common node, the incoming flow is %d units and the node injects supply %d. If local withdrawal is %d, what outflow keeps commodity-$k$ conservation satisfied?", inflow, supply, demand)
		ex := fmt.Sprintf("Conservation for commodity $k$ gives outflow = inflow + supply - demand = %d + %d - %d = %d.", inflow, supply, demand, outflow)
		return mkInt("mcf_commodity_balance", kp, q, outflow, ex, map[string]int{"inflow": inflow, "supply": supply, "demand": demand}, "units")
	default:
		d1 := limit(1, 40)
		d2 := limit(1, 40)
		c1 := limit(1, 30)
		c2 := limit(1, 30)
		cost := d1*c1 + d2*c2
		q := fmt.Sprintf("A two-commodity flow solution routes %d units of commodity 1 at unit cost %d and %d units of commodity 2 at unit cost %d with no shared-arc coupling cost. What is the total variable cost?", d1, c1, d2, c2)
		ex := fmt.Sprintf("Total variable cost is additive across commodities: %d times %d plus %d times %d = %d.", d1, c1, d2, c2, cost)
		return mkInt("mcf_two_commodity_cost", kp, q, cost, ex, map[string]int{"d1": d1, "d2": d2, "c1": c1, "c2": c2}, "cost")
	}
}

func genCPMScheduling(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 40)
		b := limit(2, 40)
		c := limit(2, 40)
		d := limit(2, 40)
		proj := maxInt(a+b, c+d)
		q := fmt.Sprintf("A project network has two parallel paths from start to finish. The first path contains activities of durations %d and %d; the second contains activities of durations %d and %d. What is the project completion time?", a, b, c, d)
		ex := fmt.Sprintf("The path lengths are %d + %d = %d and %d + %d = %d. The critical path is the longer one, so the project duration is max(%d, %d) = %d.", a, b, a+b, c, d, c+d, a+b, c+d, proj)
		return mkInt("cpm_parallel_makespan", kp, q, proj, ex, map[string]int{"a": a, "b": b, "c": c, "d": d}, "time units")
	case 2:
		ES := limit(0, 30)
		d := limit(2, 20)
		slack := limit(0, 15)
		LF := ES + d + slack
		q := fmt.Sprintf("In a CPM network an activity has earliest start %d, duration %d and latest finish %d. Compute its total slack $LF - EF$.", ES, d, LF)
		ex := fmt.Sprintf("Its earliest finish is EF = %d + %d = %d, so total slack is LF - EF = %d - %d = %d, matching LF - d - ES.", ES, d, ES+d, LF, ES+d, slack)
		return mkInt("cpm_activity_slack", kp, q, slack, ex, map[string]int{"ES": ES, "d": d, "LF": LF}, "time units")
	default:
		a := limit(2, 40)
		b := limit(2, 40)
		c := limit(2, 40)
		proj := maxInt(a+b, c)
		slack := proj - c
		q := fmt.Sprintf("A project has two parallel paths: one with activity durations %d and %d in series, the other a single activity of duration %d. How much can the single-activity path be delayed before it changes the project completion time?", a, b, c)
		ex := fmt.Sprintf("The series path lasts %d + %d = %d and the single activity lasts %d. Project time is max(%d, %d) = %d, so the single activity has slack %d - %d = %d.", a, b, a+b, c, a+b, c, proj, proj, c, slack)
		return mkInt("cpm_short_path_slack", kp, q, slack, ex, map[string]int{"a": a, "b": b, "c": c}, "time units")
	}
}

func genPERTUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 30)
		b := a + limit(2, 30)
		m := limit(a, b)
		te := (float64(a) + 4*float64(m) + float64(b)) / 6.0
		q := fmt.Sprintf("A PERT activity has optimistic time %d, most likely time %d and pessimistic time %d. Compute its expected duration $(a + 4m + b)/6$.", a, m, b)
		ex := fmt.Sprintf("The weighted average is (%d + 4 times %d + %d) divided by 6 = %.2f.", a, m, b, te)
		return mkF2("pert_expected_time", kp, q, te, ex, map[string]int{"a": a, "m": m, "b": b}, "time units")
	case 2:
		a1 := limit(1, 30)
		b1 := a1 + limit(2, 30)
		a2 := limit(1, 30)
		b2 := a2 + limit(2, 30)
		v1 := (float64(b1-a1) / 6.0) * (float64(b1-a1) / 6.0)
		v2 := (float64(b2-a2) / 6.0) * (float64(b2-a2) / 6.0)
		v := v1 + v2
		q := fmt.Sprintf("A PERT path contains two independent activities with optimistic and pessimistic ranges (%d, %d) and (%d, %d). Using $((b-a)/6)^2$ for each activity variance, compute the path duration variance.", a1, b1, a2, b2)
		ex := fmt.Sprintf("The activity variances are ((%d - %d)/6)^2 = %.4f and ((%d - %d)/6)^2 = %.4f. Independence adds them to %.4f.", b1, a1, v1, b2, a2, v2, v)
		return mkF4("pert_path_variance", kp, q, v, ex, map[string]int{"a1": a1, "b1": b1, "a2": a2, "b2": b2}, "time^2")
	default:
		a := limit(1, 30)
		b := a + limit(2, 30)
		m := limit(a, b)
		T := limit(1, 60)
		mean := (float64(a) + 4*float64(m) + float64(b)) / 6.0
		sd := float64(b-a) / 6.0
		z := (float64(T) - mean) / sd
		q := fmt.Sprintf("A critical PERT activity has optimistic time %d, most likely time %d and pessimistic time %d. For a target duration %d, compute the standardized z-score $(T - (a+4m+b)/6)/((b-a)/6)$.", a, m, b, T)
		ex := fmt.Sprintf("The mean is (%.2f), the standard deviation is %.2f and z = (%d - %.2f)/%.2f = %.2f.", mean, sd, T, mean, sd, z)
		return mkF2("pert_z_score", kp, q, z, ex, map[string]int{"a": a, "m": m, "b": b, "T": T}, "dimensionless")
	}
}

func genTimeCostCrashing(kp int) generator.Problem {
	switch kp {
	case 1:
		normalCost := limit(50, 500)
		c := limit(5, 50)
		x := limit(1, 10)
		total := normalCost + c*x
		q := fmt.Sprintf("An activity has normal cost %d and can be crashed by %d time units at a linear crashing cost of %d per unit. What is the total cost after crashing by that amount?", normalCost, x, c)
		ex := fmt.Sprintf("Crashing adds %d times %d = %d to the normal cost, giving %d + %d = %d.", c, x, c*x, normalCost, c*x, total)
		return mkInt("crash_linear_cost", kp, q, total, ex, map[string]int{"normalCost": normalCost, "c": c, "x": x}, "cost")
	case 2:
		nt := limit(5, 30)
		ct := limit(1, nt-1)
		nc := limit(20, 100)
		slope := limit(5, 50)
		cc := nc + slope*(nt-ct)
		q := fmt.Sprintf("An activity has normal time %d at cost %d and crash time %d at cost %d. Compute its linear crash-cost slope (crash cost minus normal cost) divided by (normal time minus crash time).", nt, nc, ct, cc)
		ex := fmt.Sprintf("The cost increase is %d - %d = %d and the time reduction is %d - %d = %d, so the slope is %d / %d = %d per unit time.", cc, nc, cc-nc, nt, ct, nt-ct, cc-nc, nt-ct, slope)
		return mkInt("crash_slope", kp, q, slope, ex, map[string]int{"nt": nt, "ct": ct, "nc": nc, "cc": cc}, "cost per time unit")
	default:
		costs := []int{}
		seen := map[int]bool{}
		for len(costs) < 3 {
			v := limit(5, 60)
			if !seen[v] {
				seen[v] = true
				costs = append(costs, v)
			}
		}
		c1, c2, c3 := costs[0], costs[1], costs[2]
		a1 := limit(1, 6)
		a2 := limit(1, 6)
		a3 := limit(1, 6)
		r := limit(1, a1+a2+a3)
		type act struct{ cost, cap int }
		acts := []act{{c1, a1}, {c2, a2}, {c3, a3}}
		sort.Slice(acts, func(i, j int) bool { return acts[i].cost < acts[j].cost })
		rem := r
		total := 0
		for _, a := range acts {
			if rem == 0 {
				break
			}
			take := minInt(a.cap, rem)
			total += take * a.cost
			rem -= take
		}
		q := fmt.Sprintf("Three serial activities can be crashed: activity 1 costs %d per day and allows at most %d days, activity 2 costs %d per day and allows at most %d days and activity 3 costs %d per day and allows at most %d days. What is the minimum cost to shorten the project by %d days?", c1, a1, c2, a2, c3, a3, r)
		ex := fmt.Sprintf("Sort crash costs from cheapest to most expensive (%d, %d, %d) and crash up to each capacity until all %d days are recovered. The minimum crashing cost is %d.", acts[0].cost, acts[1].cost, acts[2].cost, r, total)
		return mkInt("crash_greedy_min_cost", kp, q, total, ex, map[string]int{"c1": c1, "c2": c2, "c3": c3, "a1": a1, "a2": a2, "a3": a3, "r": r}, "cost")
	}
}

func genFacilityLocation(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 10)
		f := limit(50, 500)
		d := limit(10, 100)
		c := limit(1, 20)
		total := k*f + d*c
		q := fmt.Sprintf("An uncapacitated facility location solution opens %d facilities. Each opened facility has fixed cost %d and total demand %d is shipped at unit transportation cost %d. What is the total cost?", k, f, d, c)
		ex := fmt.Sprintf("Fixed cost is %d times %d = %d and transport cost is %d times %d = %d, so total cost is %d + %d = %d.", k, f, k*f, d, c, d*c, k*f, d*c, total)
		return mkInt("facloc_ucfl_cost", kp, q, total, ex, map[string]int{"k": k, "f": f, "d": d, "c": c}, "cost")
	case 2:
		d := limit(10, 200)
		cap := limit(5, 40)
		f := limit(50, 500)
		need := (d + cap - 1) / cap
		total := need * f
		q := fmt.Sprintf("A capacitated facility location model must serve demand %d using identical facilities of capacity %d and fixed opening cost %d each. What is the minimum total fixed cost?", d, cap, f)
		ex := fmt.Sprintf("Each facility covers %d units, so at least ceil(%d / %d) = %d facilities are open. Their fixed cost is %d times %d = %d.", cap, d, cap, need, need, f, total)
		return mkInt("facloc_capacitated_cost", kp, q, total, ex, map[string]int{"d": d, "cap": cap, "f": f}, "cost")
	default:
		fA := limit(50, 400)
		cA := limit(1, 20)
		fB := limit(50, 400)
		cB := limit(1, 20)
		d := limit(10, 100)
		costA := fA + cA*d
		costB := fB + cB*d
		best := minInt(costA, costB)
		q := fmt.Sprintf("A firm compares two sites for a single facility serving demand %d. Site A has fixed cost %d and unit transport cost %d; site B has fixed cost %d and unit transport cost %d. What is the minimum total cost?", d, fA, cA, fB, cB)
		ex := fmt.Sprintf("Site A costs %d + %d times %d = %d and site B costs %d + %d times %d = %d. The lower total is %d.", fA, cA, d, costA, fB, cB, d, costB, best)
		return mkInt("facloc_two_site_choice", kp, q, best, ex, map[string]int{"fA": fA, "cA": cA, "fB": fB, "cB": cB, "d": d}, "cost")
	}
}

func genTSPVRP(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(8, 45)
		k := limit(2, 6)
		ways := chooseInt(n, k)
		noun := pickStr([]string{"customers", "stops", "deliveries", "sites", "clients"})
		q := fmt.Sprintf("A vehicle routing instance has %d %s. How many different choices exist for the subset of %d customers assigned to the first vehicle?", n, noun, k)
		ex := fmt.Sprintf("The first vehicle receives an unordered subset of size %d from %d customers, giving the binomial coefficient C(%d, %d) = %d.", k, n, n, k, ways)
		return mkInt("vrp_subset_choices", kp, q, ways, ex, map[string]int{"n": n, "k": k}, "subsets")
	case 2:
		n := limit(4, 16)
		cons := powInt(2, n-1) - n - 1
		ctx := pickStr([]string{"metric routing", "symmetric tour design", "vehicle routing", "network inspection", "delivery scheduling", "circuit planning", "field service routing", "cable layout"})
		q := fmt.Sprintf("For a symmetric TSP formulation on %d cities in %s, how many distinct nontrivial subtour-elimination inequalities are needed when subsets of size 1, %d, n-1 and n are excluded and complementary subsets are identified?", n, ctx, n)
		ex := fmt.Sprintf("There are 2^%d total subsets; removing the empty set, %d singletons, %d co-singletons and the full set leaves 2^%d - 2 - 2(%d) subsets. Pairing each subset with its complement divides by two, giving 2^(%d) - %d - 1 = %d.", n, n, n, n, n, n-1, n, cons)
		return mkInt("vrp_subtour_constraints", kp, q, cons, ex, map[string]int{"n": n}, "inequalities")
	default:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		d3 := limit(1, 30)
		Q := limit(5, 50)
		vehicles := (d1 + d2 + d3 + Q - 1) / Q
		q := fmt.Sprintf("Three customers require deliveries of %d, %d and %d units. Each vehicle has capacity %d and may serve any subset of customers. What is the minimum number of vehicles needed?", d1, d2, d3, Q)
		ex := fmt.Sprintf("Total demand is %d + %d + %d = %d, so at least ceil(%d / %d) = %d vehicles are required.", d1, d2, d3, d1+d2+d3, d1+d2+d3, Q, vehicles)
		return mkInt("vrp_min_vehicles", kp, q, vehicles, ex, map[string]int{"d1": d1, "d2": d2, "d3": d3, "Q": Q}, "vehicles")
	}
}

func genSteinerDesign(kp int) generator.Problem {
	switch kp {
	case 1:
		f1 := limit(50, 300)
		f2 := limit(50, 300)
		c1 := limit(1, 20)
		d := limit(5, 60)
		total := f1 + f2 + c1*d
		q := fmt.Sprintf("A fixed-charge network design opens two arcs with fixed charges %d and %d. It sends %d units of flow on the first arc at unit cost %d and no flow on the second. What is the total design and flow cost?", f1, f2, d, c1)
		ex := fmt.Sprintf("Fixed charges sum to %d + %d = %d and flow cost is %d times %d = %d, giving total cost %d.", f1, f2, f1+f2, d, c1, d*c1, total)
		return mkInt("steiner_fixed_charge_cost", kp, q, total, ex, map[string]int{"f1": f1, "f2": f2, "c1": c1, "d": d}, "cost")
	case 2:
		a := limit(2, 45)
		b := limit(2, 45)
		edges := a * b
		kind := pickStr([]string{"a complete graph", "a dense transport network", "an all-pairs communication graph", "a fully connected facility graph"})
		q := fmt.Sprintf("In %s with a node set of size %d and a second node set of size %d, how many edges cross the cut separating the two sets?", kind, a, b)
		ex := fmt.Sprintf("Every node in the first set can pair with every node in the second, so the cut contains %d times %d = %d crossing edges.", a, b, edges)
		return mkInt("steiner_cut_edges", kp, q, edges, ex, map[string]int{"a": a, "b": b}, "edges")
	default:
		d := limit(10, 200)
		u := limit(5, 40)
		f := limit(50, 500)
		arcs := (d + u - 1) / u
		total := arcs * f
		q := fmt.Sprintf("A fixed-charge network design must carry demand %d across parallel candidate arcs, each of capacity %d and fixed opening cost %d. What is the minimum opening cost if arc flows may be split?", d, u, f)
		ex := fmt.Sprintf("At least ceil(%d / %d) = %d arcs are needed by capacity and each costs %d to open, so the minimum fixed cost is %d.", d, u, arcs, f, total)
		return mkInt("steiner_capacity_expansion", kp, q, total, ex, map[string]int{"d": d, "u": u, "f": f}, "cost")
	}
}
