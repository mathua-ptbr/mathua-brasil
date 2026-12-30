package gametheory

var normalFormConcepts = []concept{
	{
		id:    "games.nf.strategic_form",
		label: "Normal-form games and payoff matrices",
		families: [3]family{
			{
				kind:   "nf_form_profiles",
				params: []param{r("m", 2, 80), r("n", 2, 80)},
				compute: func(p map[string]int) int {
					return p["m"] * p["n"]
				},
				question:    "A normal-form game has {m} strategies for player 1 and {n} strategies for player 2. Find the number of pure strategy profiles.",
				explanation: "A pure strategy profile pairs one strategy for player 1 with one for player 2, so {m} times {n} gives {answer} profiles.",
			},
			{
				kind:   "nf_form_maximin",
				params: []param{r("a", 1, 50), r("b", 1, 50), r("c", 1, 50), r("d", 1, 50)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "A zero-sum normal-form game has row payoffs {a}, {b} in the top row and {c}, {d} in the bottom row. Find the row player's maximin payoff.",
				explanation: "The top row guarantees at least min({a},{b}) and the bottom row guarantees at least min({c},{d}). Taking the larger of the two row minima gives {answer}.",
			},
			{
				kind:   "nf_form_affine",
				params: []param{r("a", 2, 9), r("u", 1, 50), r("b", 1, 40)},
				compute: func(p map[string]int) int {
					return p["a"]*p["u"] + p["b"]
				},
				question:    "A normal-form payoff of {u} is transformed by multiplying it by {a} and then adding {b}. Find the transformed payoff.",
				explanation: "A positive affine payoff transformation preserves the ranking of outcomes, and here it maps {u} to {a} times {u} plus {b}, which is {answer}.",
			},
		},
	},
	{
		id:    "games.nf.strict_dominance",
		label: "Strict dominance and dominant-strategy equilibria",
		families: [3]family{
			{
				kind:   "nf_strict_dom_threshold",
				params: []param{r("b1", 1, 60), r("b2", 1, 60)},
				compute: func(p map[string]int) int {
					return maxInt(p["b1"], p["b2"]) + 1
				},
				question:    "Row strategy B yields payoff {b1} against the left column and {b2} against the right column. Row strategy A yields the same integer payoff x against both columns. Find the smallest integer x for which A strictly dominates B.",
				explanation: "Strict dominance requires x to exceed both {b1} and {b2}. The smallest integer strictly above both is max({b1},{b2}) plus 1, which equals {answer}.",
			},
			{
				kind:   "nf_strict_dom_removed",
				params: []param{r("m", 3, 70), r("n", 3, 70)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) * (p["n"] - 1)
				},
				question:    "A two-player game has {m} rows and {n} columns. Eliminating one strictly dominated strategy of each player removes one row and one column. Find the number of pure strategy profiles that remain.",
				explanation: "After removing one row and one column the reduced game has {m} minus 1 rows and {n} minus 1 columns, so the surviving profile count is ({m}-1)({n}-1) = {answer}.",
			},
			{
				kind:   "nf_strict_dom_payoff",
				params: []param{r("b1", 1, 60), r("b2", 1, 60), r("d1", 1, 30), r("d2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["b1"] + p["b2"] + p["d1"] + p["d2"]
				},
				question:    "Row B earns {b1} against the left column and {b2} against the right column. Row A earns exactly {d1} more against the left column and {d2} more against the right column. Find the sum of row A's two payoffs.",
				explanation: "Row A earns {b1}+{d1} against the left column and {b2}+{d2} against the right column. Their sum is {answer}.",
			},
		},
	},
	{
		id:    "games.nf.weak_dominance",
		label: "Weak dominance and iterated elimination",
		families: [3]family{
			{
				kind:   "nf_weak_dom_min",
				params: []param{r("b1", 1, 40), r("d", 1, 40)},
				compute: func(p map[string]int) int {
					return p["b1"] + p["d"]
				},
				question:    "Row B earns {b1} against the left column and {d} more than that against the right column. Row A earns the same integer payoff x against both columns. Find the smallest integer x for which A weakly dominates B with at least one strict inequality.",
				explanation: "The right column payoff of B is {b1}+{d}. To dominate weakly A must reach that larger payoff, and at x = {b1}+{d} it is strictly better against the left column, so the minimum is {answer}.",
			},
			{
				kind:   "nf_weak_dom_survivors",
				params: []param{r("m", 4, 80), r("n", 4, 80)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) * (p["n"] - 1)
				},
				question:    "A game starts with {m} rows and {n} columns. Iterated elimination deletes one weakly dominated row and one weakly dominated column. Find the number of pure strategy profiles that survive.",
				explanation: "One row and one column disappear, leaving {m}-1 rows and {n}-1 columns of profiles. Their product is {answer}.",
			},
			{
				kind:   "nf_weak_dom_actions",
				params: []param{r("t", 1, 20), r("e", 1, 30)},
				compute: func(p map[string]int) int {
					return p["t"] + p["e"]
				},
				question:    "Against a set of opponent actions, row strategy A weakly dominates B, tying on {t} actions and strictly beating B on {e} actions. Find the total number of opponent actions in the set.",
				explanation: "Weak dominance partitions the actions into ties and strict wins, so the total is {t}+{e} = {answer}.",
			},
		},
	},
	{
		id:    "games.nf.best_response",
		label: "Best-response correspondences",
		families: [3]family{
			{
				kind:   "nf_br_pure",
				params: []param{r("a", 1, 90), r("b", 1, 90), r("c", 1, 90), r("d", 1, 90)},
				compute: func(p map[string]int) int {
					return maxInt(p["a"], p["c"])
				},
				question:    "A two-by-two game has row payoffs {a}, {b} in the top row and {c}, {d} in the bottom row. The column player chooses the left column. Find the payoff of the row player's best response.",
				explanation: "Against the left column the row player compares {a} with {c}. The best response yields the larger payoff {answer}; the right-column payoffs {b} and {d} are irrelevant here.",
			},
			{
				kind:   "nf_br_mixed_payoff",
				params: []param{r("p10", 1, 9), r("x1", 1, 60), r("x2", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a1"] = 10 * p["x1"]
					p["a2"] = 10 * p["x2"]
					del(p, "p10", "x1", "x2")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a1"] + (100-p["p"])*p["a2"]) / 100
				},
				question:    "Against a mixed opponent strategy, row A earns {a1} against the left column and {a2} against the right column. The opponent plays the left column {p} percent of the time. Find row A's expected payoff.",
				explanation: "The expected payoff is {p} percent of {a1} plus the remaining {a2} share, which equals ({p}·{a1}+(100-{p})·{a2})/100 = {answer}.",
			},
			{
				kind:   "nf_br_threshold",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					A1 := p["base1"] + 10*(10-p["k"])
					A2 := p["base2"] - 10*p["k"]
					B1 := p["base1"]
					B2 := p["base2"]
					p["A1"], p["A2"], p["B1"], p["B2"] = A1, A2, B1, B2
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["B2"] - p["A2"]) / ((p["A1"] - p["B1"]) + (p["B2"] - p["A2"]))
				},
				question:    "Row strategy A pays {A1} against the left column and {A2} against the right column, while row strategy B pays {B1} against the left column and {B2} against the right column. If the opponent plays the left column with probability p percent, find the smallest integer p for which A is at least as good as B.",
				explanation: "Equating the expected payoffs of A and B gives p = 100·({B2}-{A2})/(({A1}-{B1})+({B2}-{A2})) = {answer} percent. Above this threshold A is the better response.",
			},
		},
	},
	{
		id:    "games.nf.pure_nash",
		label: "Pure-strategy Nash equilibrium",
		families: [3]family{
			{
				kind:   "nf_nash_deviation_count",
				params: []param{r("a", 1, 60), r("b", 1, 60), r("c", 1, 60), r("d", 1, 60), r("e", 1, 60), r("f", 1, 60), r("g", 1, 60), r("h", 1, 60)},
				compute: func(p map[string]int) int {
					count := 0
					if p["c"] > p["a"] {
						count++
					}
					if p["f"] > p["e"] {
						count++
					}
					return count
				},
				question:    "In a two-by-two game the payoff pairs are ({a},{e}) at top-left, ({b},{f}) at top-right, ({c},{g}) at bottom-left and ({d},{h}) at bottom-right, with row payoff listed first. Find the number of profitable unilateral deviations available at the top-left profile.",
				explanation: "At the top-left profile the row player can switch rows for {c} instead of {a}, and the column player can switch columns for {f} instead of {e}. Counting the strict improvements gives {answer}.",
			},
			{
				kind:   "nf_nash_pure_count",
				params: []param{r("a", 1, 50), r("b", 1, 50), r("c", 1, 50), r("d", 1, 50), r("e", 1, 50), r("f", 1, 50), r("g", 1, 50), r("h", 1, 50)},
				compute: func(p map[string]int) int {
					count := 0
					if p["a"] >= p["c"] && p["e"] >= p["f"] {
						count++
					}
					if p["b"] >= p["d"] && p["f"] >= p["e"] {
						count++
					}
					if p["c"] >= p["a"] && p["g"] >= p["h"] {
						count++
					}
					if p["d"] >= p["b"] && p["h"] >= p["g"] {
						count++
					}
					return count
				},
				question:    "A two-by-two game has payoff pairs ({a},{e}) at top-left, ({b},{f}) at top-right, ({c},{g}) at bottom-left and ({d},{h}) at bottom-right, with row payoff listed first. Find the number of pure Nash equilibria.",
				explanation: "A cell is a pure Nash equilibrium exactly when its row payoff is weakly maximal in that column and its column payoff is weakly maximal in that row. Checking all four cells gives {answer} equilibria.",
			},
			{
				kind:   "nf_nash_unique_payoff",
				params: []param{r("r2L", 1, 50), r("r2R", 1, 50), r("m1", 1, 30), r("m2", 1, 30), r("c2R1", 1, 50), r("c2R2", 1, 50), r("n1", 1, 30), r("n2", 1, 30)},
				derive: func(p map[string]int) {
					a := p["r2L"] + p["m1"]
					b := p["r2R"] + p["m2"]
					c := p["r2L"]
					d := p["r2R"]
					e := p["c2R1"] + p["n1"]
					f := p["c2R1"]
					g := p["c2R2"] + p["n2"]
					h := p["c2R2"]
					p["a"], p["b"], p["c"], p["d"] = a, b, c, d
					p["e"], p["f"], p["g"], p["h"] = e, f, g, h
					del(p, "r2L", "r2R", "m1", "m2", "c2R1", "c2R2", "n1", "n2")
				},
				compute: func(p map[string]int) int {
					return p["a"]
				},
				question:    "In a two-by-two game the payoff pairs are ({a},{e}) at top-left, ({b},{f}) at top-right, ({c},{g}) at bottom-left and ({d},{h}) at bottom-right, with row payoff listed first. Row 1 strictly dominates row 2 and column 1 strictly dominates column 2. Find the row player's payoff in the unique pure Nash equilibrium.",
				explanation: "Strict dominance selects row 1 for the row player and column 1 for the column player. The equilibrium is the top-left cell, where the row player receives {answer}.",
			},
		},
	},
	{
		id:    "games.nf.mixed_strategies",
		label: "Mixed strategies and expected payoffs",
		families: [3]family{
			{
				kind:   "nf_mixed_expected",
				params: []param{r("p10", 1, 9), r("x1", 1, 50), r("x2", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a1"] = 10 * p["x1"]
					p["a2"] = 10 * p["x2"]
					del(p, "p10", "x1", "x2")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a1"] + (100-p["p"])*p["a2"]) / 100
				},
				question:    "A row player mixes between two pure strategies, choosing the first with probability {p} percent. Against the opponent's chosen column the two strategies pay {a1} and {a2}. Find the expected payoff of the mixed strategy.",
				explanation: "Weighting the two payoffs by the mixing probability gives ({p}·{a1}+(100-{p})·{a2})/100 = {answer}.",
			},
			{
				kind:   "nf_mixed_both",
				params: []param{r("pp", 1, 9), r("qq", 1, 9), r("x1", 1, 30), r("x2", 1, 30), r("x3", 1, 30), r("x4", 1, 30)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["pp"]
					p["q"] = 10 * p["qq"]
					p["a11"] = 100 * p["x1"]
					p["a12"] = 100 * p["x2"]
					p["a21"] = 100 * p["x3"]
					p["a22"] = 100 * p["x4"]
					del(p, "pp", "qq", "x1", "x2", "x3", "x4")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["q"]*p["a11"] + p["p"]*(100-p["q"])*p["a12"] + (100-p["p"])*p["q"]*p["a21"] + (100-p["p"])*(100-p["q"])*p["a22"]) / 10000
				},
				question:    "A two-by-two game has row payoffs {a11} top-left, {a12} top-right, {a21} bottom-left and {a22} bottom-right. The row player chooses the top row with probability {p} percent and the column player chooses the left column with probability {q} percent. Find the row player's expected payoff.",
				explanation: "Multiplying the four cell probabilities by their row payoffs gives the expected value {answer}.",
			},
			{
				kind:   "nf_mixed_uniform",
				params: []param{r("a", 1, 50), r("n", 2, 30), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["b"] = 2 * p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["a"] + (p["b"]/2)*(p["n"]-1)
				},
				question:    "Against a fixed opponent column, a row player has {n} pure strategies. The first pays {a} and each following strategy pays {b} more than the previous one. Find the expected payoff of the uniform mixed strategy over all {n} strategies.",
				explanation: "The uniform mixed strategy averages an arithmetic progression with first term {a} and common difference {b}. The average is {a}+{b}·({n}-1)/2 = {answer}.",
			},
		},
	},
	{
		id:    "games.nf.indifference_support",
		label: "Indifference principle and support enumeration",
		families: [3]family{
			{
				kind:   "nf_indiff_mix_percent",
				params: []param{r("base", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					base := p["base"]
					k := p["k"]
					p["A"] = base + 10*(10-k)
					p["B"] = base
					p["C"] = base
					p["D"] = base + 10*k
					del(p, "base", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["D"] - p["C"]) / ((p["A"] - p["C"]) + (p["D"] - p["B"]))
				},
				question:    "In a two-by-two game the column player's payoffs are {A}, {B} in the top row and {C}, {D} in the bottom row. Find the percentage probability on the top row that makes the column player indifferent between the two columns.",
				explanation: "Setting p{A}+(1-p){C} equal to p{B}+(1-p){D} and solving for the percentage p gives 100·({D}-{C})/(({A}-{C})+({D}-{B})) = {answer} percent.",
			},
			{
				kind:   "nf_indiff_support_pairs",
				params: []param{r("m", 2, 14), r("n", 2, 14)},
				compute: func(p map[string]int) int {
					return (ipow(2, p["m"]) - 1) * (ipow(2, p["n"]) - 1)
				},
				question:    "A two-player game has {m} strategies for player 1 and {n} strategies for player 2. Find the number of nonempty support pairs that support enumeration must consider.",
				explanation: "Player 1 has 2 to the power m-1 nonempty supports and player 2 has 2 to the power n-1 nonempty supports. Multiplying gives {answer} support pairs.",
			},
			{
				kind:   "nf_indiff_value",
				params: []param{r("v", 200, 400), r("u", 10, 20), r("w", 10, 20), r("rr", 1, 9), r("ss", 1, 9)},
				derive: func(p map[string]int) {
					v, u, w, rr, ss := p["v"], p["u"], p["w"], p["rr"], p["ss"]
					p["a"] = v + u*rr
					p["b"] = v - u*ss
					p["c"] = v - w*rr
					p["d"] = v + w*ss
					del(p, "v", "u", "w", "rr", "ss")
				},
				compute: func(p map[string]int) int {
					return (p["a"]*p["d"] - p["b"]*p["c"]) / (p["a"] - p["b"] - p["c"] + p["d"])
				},
				question:    "A zero-sum two-by-two game has row payoffs {a}, {b} in the top row and {c}, {d} in the bottom row. Find the value of the game.",
				explanation: "For a nondegenerate two-by-two zero-sum game the value is (ad-bc)/(a-b-c+d). Substituting the entries gives {answer}.",
			},
		},
	},
	{
		id:    "games.nf.nash_existence",
		label: "Nash's existence theorem for finite games",
		families: [3]family{
			{
				kind:   "nf_exist_simplex_dim",
				params: []param{r("n", 2, 8), r("m", 2, 30)},
				compute: func(p map[string]int) int {
					return p["n"] * (p["m"] - 1)
				},
				question:    "A finite normal-form game has {n} players and each player has {m} pure strategies. Find the dimension of the product of the players' mixed strategy simplices.",
				explanation: "Each player's mixed strategy simplex over {m} strategies has dimension {m}-1. Across {n} players the product space has dimension {n}·({m}-1) = {answer}.",
			},
			{
				kind:   "nf_exist_degrees",
				params: []param{r("m", 2, 60), r("n", 2, 60)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) + (p["n"] - 1)
				},
				question:    "A two-player finite game gives player 1 {m} pure strategies and player 2 {n} pure strategies. Find the total number of free probability parameters needed to specify a completely mixed strategy pair.",
				explanation: "Player 1 has {m}-1 free probabilities and player 2 has {n}-1. Their sum is {answer}.",
			},
			{
				kind:   "nf_exist_profiles3",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("c", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] * p["b"] * p["c"]
				},
				question:    "A finite three-player game has {a} strategies for player 1, {b} for player 2 and {c} for player 3. Find the number of pure strategy profiles.",
				explanation: "Independent choices across the three players multiply, giving {a}·{b}·{c} = {answer} pure profiles.",
			},
		},
	},
	{
		id:    "games.nf.correlated_equilibrium",
		label: "Correlated equilibrium and linear constraints",
		families: [3]family{
			{
				kind:   "nf_ce_missing_prob",
				params: []param{r("a", 5, 30), r("b", 5, 30), r("c", 5, 30)},
				compute: func(p map[string]int) int {
					return 100 - p["a"] - p["b"] - p["c"]
				},
				question:    "A mediator correlates a two-by-two game by assigning probabilities {a}, {b} and {c} percent to three outcomes. Find the percentage probability assigned to the fourth outcome.",
				explanation: "The distribution must sum to 100 percent, so the remaining probability is 100-{a}-{b}-{c} = {answer} percent.",
			},
			{
				kind:   "nf_ce_constraints",
				params: []param{r("n", 2, 6), r("m", 2, 12)},
				compute: func(p map[string]int) int {
					return p["n"] * p["m"] * (p["m"] - 1)
				},
				question:    "A correlated equilibrium is defined for {n} players, each with {m} actions. Find the number of obedience constraints that must be satisfied.",
				explanation: "Each player has {m} possible recommendations and {m}-1 alternative deviations for each recommendation. Across {n} players the count is {n}·{m}·({m}-1) = {answer}.",
			},
			{
				kind:   "nf_ce_expected_payoff",
				params: []param{r("a", 1, 98), r("b", 1, 98), r("c", 1, 98), r("x1", 1, 30), r("x2", 1, 30), r("x3", 1, 30), r("x4", 1, 30)},
				derive: func(p map[string]int) {
					c1, c2, c3 := sortThree(p["a"], p["b"], p["c"])
					p["p11"] = c1
					p["p12"] = c2 - c1
					p["p21"] = c3 - c2
					p["p22"] = 100 - c3
					p["u11"] = 100 * p["x1"]
					p["u12"] = 100 * p["x2"]
					p["u21"] = 100 * p["x3"]
					p["u22"] = 100 * p["x4"]
					del(p, "a", "b", "c", "x1", "x2", "x3", "x4")
				},
				compute: func(p map[string]int) int {
					return (p["p11"]*p["u11"] + p["p12"]*p["u12"] + p["p21"]*p["u21"] + p["p22"]*p["u22"]) / 100
				},
				question:    "A mediator recommends outcomes in a two-by-two game with probabilities {p11}, {p12}, {p21} and {p22} percent. The row player's payoffs at the four outcomes are {u11}, {u12}, {u21} and {u22}. Find the row player's expected payoff.",
				explanation: "Weighting each row payoff by its outcome probability and dividing by 100 gives {answer}.",
			},
		},
	},
	{
		id:    "games.nf.potential_congestion",
		label: "Potential games and congestion equilibria",
		families: [3]family{
			{
				kind:   "nf_pot_cost_change",
				params: []param{r("a", 2, 20), r("k", 2, 30), r("j", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"] * (p["j"] + 1 - p["k"])
				},
				question:    "A congestion resource with latency equal to {a} times its number of users currently serves {k} players. A player considers moving to a second resource with the same latency rule that currently serves {j} players. Find the change in that player's cost from moving.",
				explanation: "Before moving the cost is {a}·{k}. After moving the new resource has {j}+1 users and cost {a}·({j}+1). The change is {answer}.",
			},
			{
				kind:   "nf_pot_total_cost",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("k1", 1, 30), r("k2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k1"]*p["k1"] + p["b"]*p["k2"]*p["k2"]
				},
				question:    "Resource 1 has {k1} users and latency {a} times its user count. Resource 2 has {k2} users and latency {b} times its user count. Find the total latency cost summed over all users.",
				explanation: "Each of the {k1} users pays {a}·{k1} and each of the {k2} users pays {b}·{k2}. The total is {a}·{k1} squared + {b}·{k2} squared = {answer}.",
			},
			{
				kind:   "nf_pot_rosenthal",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("k1", 1, 30), r("k2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k1"]*(p["k1"]+1)/2 + p["b"]*p["k2"]*(p["k2"]+1)/2
				},
				question:    "In a two-resource congestion game, resource 1 has latency slope {a} and {k1} users, while resource 2 has slope {b} and {k2} users. Find the value of Rosenthal's exact potential function.",
				explanation: "Rosenthal's potential sums each resource's slopes over user counts 1 through k. Here it is {a}·{k1}·({k1}+1)/2 + {b}·{k2}·({k2}+1)/2 = {answer}.",
			},
		},
	},
}
