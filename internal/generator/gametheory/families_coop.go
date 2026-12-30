package gametheory

func pivotal3(weights [3]int, player, quota int) int {
	others := [2]int{}
	idx := 0
	for i := 0; i < 3; i++ {
		if i != player {
			others[idx] = weights[i]
			idx++
		}
	}
	count := 0
	for mask := 0; mask < 4; mask++ {
		sum := 0
		if mask&1 != 0 {
			sum += others[0]
		}
		if mask&2 != 0 {
			sum += others[1]
		}
		if sum < quota && sum+weights[player] >= quota {
			count++
		}
	}
	return count
}

var cooperativeConcepts = []concept{
	{
		id:    "games.coop.tu_games",
		label: "Transferable-utility coalitional games",
		families: [3]family{
			{
				kind:   "coop_tu_coalition_value",
				params: []param{r("a", 1, 50), r("b", 1, 30), r("k", 2, 50)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k"] + p["b"]*p["k"]*(p["k"]-1)/2
				},
				question:    "A transferable-utility game assigns a coalition S the value v(S) equal to {a} times its size plus {b} times the number of unordered pairs inside S. Find v(S) for a coalition of {k} players.",
				explanation: "The coalition has {k} members and {k}·({k}-1)/2 unordered pairs. Substituting gives {a}·{k}+{b}·{k}·({k}-1)/2 = {answer}.",
			},
			{
				kind:   "coop_tu_cost_saving",
				params: []param{r("F", 10, 500), r("m", 1, 50), r("k", 2, 30)},
				compute: func(p map[string]int) int {
					return p["k"]*p["F"] - p["F"]
				},
				question:    "A transferable-utility cost game assigns a coalition S the cost {F} plus {m} per member. Find the cost saving from forming one coalition of {k} players relative to all {k} players acting as singletons.",
				explanation: "Singleton costs sum to {k}·({F}+{m}) while the coalition costs {F}+{m}·{k}. Their difference is {k}·{F}-{F} = {answer}; the marginal cost {m} cancels.",
			},
			{
				kind:   "coop_tu_distinguished_containing",
				params: []param{r("k", 1, 4), r("d", 0, 10)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return ipow(2, p["n"]-p["k"])
				},
				question:    "A transferable-utility game has {n} players, of whom {k} are distinguished. Find the number of coalitions that contain all {k} distinguished players.",
				explanation: "Each of the other {n}-{k} players may be included or excluded independently, so the count is 2 to the power ({n}-{k}) = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.core_imputations",
		label: "Imputations and the core of a coalitional game",
		families: [3]family{
			{
				kind:   "coop_core_max_x3",
				params: []param{r("v1", 1, 100), r("v2", 1, 100), r("v3", 1, 100), r("s", 1, 300)},
				derive: func(p map[string]int) {
					p["V"] = p["v1"] + p["v2"] + p["v3"] + p["s"]
					del(p, "s")
				},
				compute: func(p map[string]int) int {
					return p["V"] - p["v1"] - p["v2"]
				},
				question:    "A three-player cooperative game has grand-coalition value {V} and singleton values {v1}, {v2} and {v3}. Find the largest payoff player 3 can receive in an imputation that is efficient and individually rational for players 1 and 2.",
				explanation: "Efficiency gives x3 = {V}-x1-x2. The smallest allowed payoffs to players 1 and 2 are {v1} and {v2}, so the largest x3 is {V}-{v1}-{v2} = {answer}, which is at least {v3}.",
			},
			{
				kind:   "coop_core_min_x2",
				params: []param{r("v12", 20, 200), r("x1", 1, 150), r("v2", 10, 50)},
				compute: func(p map[string]int) int {
					return maxInt(p["v12"]-p["x1"], p["v2"])
				},
				question:    "In a three-player cooperative game the coalition of players 1 and 2 has value {v12}, player 1 receives {x1} and player 2 has singleton value {v2}. Find the smallest payoff to player 2 that satisfies both individual rationality and the core constraint for their pair coalition.",
				explanation: "Individual rationality requires x2 at least {v2}, and the core constraint x1+x2 at least {v12} requires x2 at least {v12}-{x1}. The tighter lower bound is {answer}.",
			},
			{
				kind:   "coop_core_min_grand",
				params: []param{r("p2", 1, 200)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return 3 * p["p"] / 2
				},
				question:    "A symmetric three-player cooperative game gives every two-player coalition value {p}. Find the minimum integer grand-coalition value for which the equal split lies in the core.",
				explanation: "Under the equal split a pair receives two thirds of the grand value V, and the core requires 2V/3 to be at least {p}. Thus V must be at least 3·{p}/2 = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.bondareva_shapley",
		label: "Balanced collections and the Bondareva-Shapley theorem",
		families: [3]family{
			{
				kind:   "coop_bs_balanced_weight",
				params: []param{r("p2", 1, 150)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return 3 * p["p"] / 2
				},
				question:    "Consider the balanced collection that assigns weight 1/2 to each of the three two-player coalitions of a three-player game. Each pair has value {p}. Find the weighted sum of coalition values in the Bondareva-Shapley inequality.",
				explanation: "Three pairs each carry weight 1/2 and value {p}, so the weighted sum is 3·{p}/2 = {answer}.",
			},
			{
				kind:   "coop_bs_surplus",
				params: []param{r("p2", 1, 100), r("V", 1, 600)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return p["V"] - 3*p["p"]/2
				},
				question:    "A three-player game has grand-coalition value {V} and every pair has value {p}. For the balanced collection with weight 1/2 on each pair, find the grand value minus the weighted sum of pair values.",
				explanation: "The weighted pair sum is 3·{p}/2. Subtracting it from {V} gives {answer}; a nonnegative value means this balanced inequality holds.",
			},
			{
				kind:   "coop_bs_gap",
				params: []param{r("p2", 1, 100), r("V", 1, 600)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return maxInt(0, 3*p["p"]/2-p["V"])
				},
				question:    "A three-player game has pair values {p} and grand-coalition value {V}. Find the minimum increase in the grand-coalition value needed to satisfy the Bondareva-Shapley inequality for the balanced collection that puts weight 1/2 on each pair.",
				explanation: "The inequality requires {V} to be at least 3·{p}/2. The shortfall, capped at zero, is {answer}.",
			},
		},
	},
	{
		id:    "games.coop.shapley_value",
		label: "Shapley value and marginal contributions",
		families: [3]family{
			{
				kind:   "coop_shapley_3player",
				params: []param{r("x1", 1, 20), r("x2", 1, 20), r("x3", 1, 20), r("x12", 1, 20), r("x13", 1, 20), r("x23", 1, 20), r("xN", 1, 20)},
				derive: func(p map[string]int) {
					for _, key := range []string{"x1", "x2", "x3", "x12", "x13", "x23", "xN"} {
						p["v"+key[1:]] = 6 * p[key]
						delete(p, key)
					}
				},
				compute: func(p map[string]int) int {
					return (2*p["v1"] + (p["v12"] - p["v2"]) + (p["v13"] - p["v3"]) + 2*(p["vN"]-p["v23"])) / 6
				},
				question:    "A three-player transferable-utility game has v(1)={v1}, v(2)={v2}, v(3)={v3}, v(12)={v12}, v(13)={v13}, v(23)={v23} and v(123)={vN}. Find the Shapley value of player 1.",
				explanation: "The Shapley value of player 1 averages marginal contributions with weights determined by ordering positions. The calculation gives {answer}.",
			},
			{
				kind:   "coop_shapley_quadratic",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("n", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["n"]
				},
				question:    "An {n}-player transferable-utility game gives every coalition S the value {a} times the size of S plus {b} times the square of the size of S. Find the Shapley value of any player.",
				explanation: "Adding a player to a coalition of size k contributes {a}+{b}·(2k+1). In a random ordering k is uniform on 0 through {n}-1, and averaging 2k+1 gives {n}. Thus each player receives {a}+{b}·{n} = {answer}.",
			},
			{
				kind:   "coop_shapley_linearity",
				params: []param{r("a", 1, 200), r("b", 1, 200)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]
				},
				question:    "Player 1 has Shapley value {a} in the game v and Shapley value {b} in the game w. Find player 1's Shapley value in the sum game v+w.",
				explanation: "The Shapley value is linear in the characteristic function, so the values add: {a}+{b} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.banzhaf_index",
		label: "Weighted voting games and Banzhaf power index",
		families: [3]family{
			{
				kind:   "coop_banzhaf_pivotal_count",
				params: []param{r("w1", 1, 10), r("w2", 1, 10), r("w3", 1, 10), r("q", 2, 25)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					return pivotal3([3]int{p["w1"], p["w2"], p["w3"]}, 0, p["q"])
				},
				question:    "A weighted voting game has player weights {w1}, {w2} and {w3} with quota {q}. Find the raw Banzhaf pivotal count of player 1, the number of coalitions of the other players for which player 1 is pivotal.",
				explanation: "Player 1 is pivotal for a coalition of others when their combined weight is below {q} but adding {w1} reaches or exceeds {q}. Enumerating the four coalitions of players 2 and 3 gives {answer}.",
			},
			{
				kind:   "coop_banzhaf_total_pivotal",
				params: []param{r("w1", 1, 8), r("w2", 1, 8), r("w3", 1, 8), r("q", 2, 20)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					w := [3]int{p["w1"], p["w2"], p["w3"]}
					return pivotal3(w, 0, p["q"]) + pivotal3(w, 1, p["q"]) + pivotal3(w, 2, p["q"])
				},
				question:    "A weighted voting game has weights {w1}, {w2} and {w3} with quota {q}. Find the total raw Banzhaf pivotal count summed over all three players.",
				explanation: "For each player, count coalitions of the other two that fall short of {q} but reach {q} when that player joins. Summing the three raw counts gives {answer}.",
			},
			{
				kind:   "coop_banzhaf_index_percent",
				params: []param{r("w1", 1, 8), r("w2", 1, 8), r("w3", 1, 8), r("q", 2, 20)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					w := [3]int{p["w1"], p["w2"], p["w3"]}
					raw1 := pivotal3(w, 0, p["q"])
					total := raw1 + pivotal3(w, 1, p["q"]) + pivotal3(w, 2, p["q"])
					if total == 0 {
						return 0
					}
					return (100*raw1 + total/2) / total
				},
				question:    "A weighted voting game has weights {w1}, {w2} and {w3} with quota {q}. Find player 1's normalized Banzhaf power index expressed as a percentage rounded to the nearest whole percent.",
				explanation: "Player 1's raw pivotal count is divided by the sum of all three raw pivotal counts and multiplied by 100. Rounding to the nearest whole percent gives {answer} percent.",
			},
		},
	},
	{
		id:    "games.coop.nucleolus",
		label: "Excess vectors and the nucleolus",
		families: [3]family{
			{
				kind:   "coop_nuc_excess",
				params: []param{r("vS", 1, 200), r("x1", 1, 100), r("x2", 1, 100)},
				compute: func(p map[string]int) int {
					return p["vS"] - p["x1"] - p["x2"]
				},
				question:    "A coalition S has worth {vS} and an allocation gives its two members {x1} and {x2}. Find the excess e(S,x) = v(S) - x(S) of the coalition.",
				explanation: "The coalition receives {x1}+{x2}, so its excess is {vS}-({x1}+{x2}) = {answer}.",
			},
			{
				kind:   "coop_nuc_least_core_excess",
				params: []param{r("p", 1, 100), r("v3", 1, 100)},
				derive: func(p map[string]int) {
					p["V"] = 3 * p["v3"]
					del(p, "v3")
				},
				compute: func(p map[string]int) int {
					return p["p"] - 2*p["V"]/3
				},
				question:    "A symmetric three-player game has grand-coalition value {V} and every pair has value {p}. Under the equal division allocation, find the excess of a two-player coalition.",
				explanation: "Each player receives {V}/3, so a pair receives 2·{V}/3. Its excess is {p}-2·{V}/3 = {answer}.",
			},
			{
				kind:   "coop_nuc_symmetric_share",
				params: []param{r("k", 1, 100), r("n", 2, 12)},
				derive: func(p map[string]int) {
					p["V"] = p["k"] * p["n"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return p["V"] / p["n"]
				},
				question:    "In a symmetric {n}-player transferable-utility game with grand-coalition value {V}, find the payoff each player receives under the nucleolus.",
				explanation: "Symmetry makes the nucleolus equal division of the grand value, so each of the {n} players receives {V}/{n} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.convex_games",
		label: "Supermodular convex cooperative games",
		families: [3]family{
			{
				kind:   "coop_convex_marginal",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("k", 0, 50)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*(2*p["k"]+1)
				},
				question:    "A convex cooperative game gives every coalition S the value {a} times its size plus {b} times the square of its size. Find the marginal contribution of a new player to an existing coalition of size {k}.",
				explanation: "The difference v(S union i)-v(S) with |S|={k} is {a}+{b}·((k+1) squared-k squared) = {a}+{b}·(2·{k}+1) = {answer}.",
			},
			{
				kind:   "coop_convex_shapley",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("n", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["n"]
				},
				question:    "An {n}-player convex game assigns coalition S the value {a} times its size plus {b} times its squared size. Find any player's Shapley value.",
				explanation: "Averaging the increasing marginal contributions {a}+{b}·(2k+1) over k equal to 0 through {n}-1 gives {a}+{b}·{n} = {answer}.",
			},
			{
				kind:   "coop_convex_core_slack",
				params: []param{r("b", 1, 50), r("k", 1, 30), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] * p["k"] * (p["n"] - p["k"])
				},
				question:    "An {n}-player convex game gives coalition S value a·|S|+{b}·|S| squared and gives each player its Shapley payoff. Find the surplus of a coalition of {k} players over the value v(S) it could earn alone.",
				explanation: "Each player receives a+{b}·{n}, so the coalition receives {k}·(a+{b}·{n}). Subtracting a·{k}+{b}·{k} squared leaves {b}·{k}·({n}-{k}) = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.stable_matching",
		label: "Two-sided matching and Gale-Shapley deferred acceptance",
		families: [3]family{
			{
				kind:   "coop_match_partial_matching",
				params: []param{r("n", 2, 6), r("d", 0, 40)},
				derive: func(p map[string]int) {
					p["m"] = p["n"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["n"])
				},
				question:    "A one-to-one matching market has {n} men and {m} women. Find the number of matchings that pair every man with a distinct woman.",
				explanation: "The first man has {m} choices, the next has {m}-1 and so on for {n} men. This falling product equals {answer}.",
			},
			{
				kind:   "coop_match_blocking_pairs",
				params: []param{r("n", 2, 150)},
				compute: func(p map[string]int) int {
					return p["n"] * (p["n"] - 1)
				},
				question:    "A stable matching has matched all {n} men to {n} women. Find the number of unmatched man-woman pairs that could potentially block the matching.",
				explanation: "There are {n}·{n} man-woman pairs in total, of which {n} are matched. The remaining {n}·{n}-{n} = {answer} pairs are the candidates for blocking.",
			},
			{
				kind:   "coop_match_max_proposals",
				params: []param{r("n", 2, 150)},
				compute: func(p map[string]int) int {
					return p["n"] * p["n"]
				},
				question:    "Gale-Shapley deferred acceptance runs with {n} men and {n} women, and no man proposes to the same woman twice. Find the upper bound on the total number of proposals.",
				explanation: "Each of the {n} men can propose to at most {n} women once each, so the total number of proposals is at most {n}·{n} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.top_trading_cycles",
		label: "House allocation and top trading cycles",
		families: [3]family{
			{
				kind:   "coop_ttc_remaining_agents",
				params: []param{r("k", 1, 50), r("r", 1, 50)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["r"]
					del(p, "r")
				},
				compute: func(p map[string]int) int {
					return p["n"] - p["k"]
				},
				question:    "In a top trading cycles market with {n} agents, the first cycle identified by the algorithm contains {k} agents. Find the number of agents still waiting for a house after that cycle is removed.",
				explanation: "The cycle assigns houses to and removes its {k} members, leaving {n}-{k} = {answer} agents.",
			},
			{
				kind:   "coop_ttc_assignments",
				params: []param{r("n", 2, 5), r("d", 0, 40)},
				derive: func(p map[string]int) {
					p["m"] = p["n"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["n"])
				},
				question:    "A house allocation problem has {m} houses and {n} agents, and each agent must receive a distinct house. Find the number of possible assignments.",
				explanation: "The agents receive distinct houses, so the number of assignments is {m}·({m}-1)·... with {n} factors, which equals {answer}.",
			},
			{
				kind:   "coop_ttc_preference_lists",
				params: []param{r("k", 2, 5), r("d", 0, 30)},
				derive: func(p map[string]int) {
					p["m"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["k"])
				},
				question:    "A house allocation market has {m} houses, and one top-trading-cycles participant submits an ordered list of {k} distinct houses. Find the number of possible ordered lists.",
				explanation: "Choosing an ordered list of {k} distinct houses from {m} gives {m}·({m}-1)·... with {k} factors, which is {answer}.",
			},
		},
	},
	{
		id:    "games.coop.coalition_formation",
		label: "Hedonic games and coalition structure stability",
		families: [3]family{
			{
				kind:   "coop_coal_per_member",
				params: []param{r("a", 1, 100), r("b", 1, 40), r("k", 2, 60)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["k"]
				},
				question:    "In a hedonic game a coalition of size {k} generates total value {a}·{k}+{b}·{k} squared and divides it equally among its members. Find each member's payoff.",
				explanation: "Total value is {k}·({a}+{b}·{k}), so dividing equally among {k} members gives {a}+{b}·{k} = {answer}.",
			},
			{
				kind:   "coop_coal_deviation_gain",
				params: []param{r("B", 100, 1000), r("C", 1, 50), r("k", 2, 60)},
				compute: func(p map[string]int) int {
					return (p["B"] - p["C"]) - (p["B"] - p["C"]*p["k"])
				},
				question:    "A player in a coalition of size {k} receives payoff {B}-{C}·{k}. Leaving forms a singleton coalition with payoff {B}-{C}. Find the payoff gain from leaving the coalition.",
				explanation: "The singleton payoff minus the current payoff is ({B}-{C})-({B}-{C}·{k}) = {C}·({k}-1) = {answer}.",
			},
			{
				kind:   "coop_coal_structure_count",
				params: []param{r("k", 2, 20), r("q", 2, 60)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] * p["q"]
					del(p, "q")
				},
				compute: func(p map[string]int) int {
					return p["n"] / p["k"]
				},
				question:    "A coalition structure partitions {n} players into disjoint coalitions of size {k}. Find the number of coalitions in the structure.",
				explanation: "Dividing the {n} players into groups of {k} produces {n}/{k} = {answer} coalitions.",
			},
		},
	},
}
