package gametheory

var extensiveFormConcepts = []concept{
	{
		id:    "games.ef.game_trees",
		label: "Extensive-form games and information sets",
		families: [3]family{
			{
				kind:   "ef_tree_terminals",
				params: []param{r("b", 2, 8), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["b"], p["d"])
				},
				question:    "A full extensive-form game tree branches into {b} successors at every decision node and has depth {d}, with the root at depth 0 and terminal histories at depth {d}. Find the number of terminal histories.",
				explanation: "Each of the {d} plies multiplies the number of histories by {b}, so the tree has {b} to the power d = {answer} terminal histories.",
			},
			{
				kind:   "ef_tree_strategies",
				params: []param{r("a", 2, 9), r("h", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["a"], p["h"])
				},
				question:    "A player with perfect recall acts at {h} information sets, and at each information set the player has {a} available actions. Find the number of pure strategies of that player.",
				explanation: "A pure strategy specifies one action at every information set independently, so there are {a} to the power h = {answer} pure strategies.",
			},
			{
				kind:   "ef_tree_edges",
				params: []param{r("b", 2, 7), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return p["b"] * (ipow(p["b"], p["d"]) - 1) / (p["b"] - 1)
				},
				question:    "A complete {b}-ary game tree has depth {d}, with the root at depth 0 and leaves at depth {d}. Find the total number of edges in the tree.",
				explanation: "The tree contains 1+{b}+...+{b} to the power d nodes, so its edge count is the sum of the edges leaving depths 0 through {d}-1. This evaluates to {answer}.",
			},
		},
	},
	{
		id:    "games.ef.backward_induction",
		label: "Backward induction in perfect-information games",
		families: [3]family{
			{
				kind:   "ef_bi_last_mover",
				params: []param{r("u", 1, 200), r("v", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(p["u"], p["v"])
				},
				question:    "At the final decision node of a perfect-information game the mover can end the game with payoff {u} or with payoff {v}. Find the payoff selected by backward induction.",
				explanation: "The last mover compares {u} and {v} and chooses the larger payoff, so backward induction selects {answer}.",
			},
			{
				kind:   "ef_bi_rollback",
				params: []param{r("u1", 1, 200), r("u2", 1, 200), r("u3", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(p["u1"], minInt(p["u2"], p["u3"]))
				},
				question:    "Player 1 moves first and can either end with payoff {u1} or pass to player 2. If player 2 moves, player 2 chooses between terminal payoffs {u2} and {u3} for player 1 while minimizing player 1's payoff. Find player 1's payoff under backward induction.",
				explanation: "At player 2's node the continuation value is min({u2},{u3}). Player 1 then chooses the better of that continuation value and {u1}, giving {answer}.",
			},
			{
				kind:   "ef_bi_takeaway",
				params: []param{r("k", 2, 80), r("rem", 1, 2)},
				derive: func(p map[string]int) {
					p["n"] = 3*p["k"] + p["rem"]
					del(p, "k", "rem")
				},
				compute: func(p map[string]int) int {
					return p["n"] % 3
				},
				question:    "Players alternate removing 1 or 2 tokens from a pile, and the player who takes the last token wins. There are {n} tokens at the start. Find the number of tokens the first player must remove on the first move to force a win.",
				explanation: "Backward induction shows that multiples of 3 are losing positions. Since {n} leaves remainder {answer} modulo 3, removing {answer} token or tokens leaves a multiple of 3 for the opponent.",
			},
		},
	},
	{
		id:    "games.ef.subgame_perfect",
		label: "Subgame-perfect Nash equilibrium",
		families: [3]family{
			{
				kind:   "ef_spne_proper_subgames",
				params: []param{r("b", 2, 7), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return (ipow(p["b"], p["d"])-1)/(p["b"]-1) - 1
				},
				question:    "A complete {b}-ary game tree of depth {d} has perfect information, with a decision node at every nonterminal node. Find the number of proper subgames.",
				explanation: "The tree has (b to the power d-1)/(b-1) decision nodes, and every decision node except the root roots a proper subgame. Thus the count is {answer}.",
			},
			{
				kind:   "ef_spne_tree_value",
				params: []param{r("a", 1, 200), r("b", 1, 200), r("c", 1, 200), r("d", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "Player 1 at the root chooses between branch A and branch B. On branch A, player 2 chooses between payoffs {a} and {b} for player 1; on branch B, player 2 chooses between payoffs {c} and {d}. Find player 1's payoff in the subgame-perfect equilibrium.",
				explanation: "Solving each subgame by backward induction gives min({a},{b}) on branch A and min({c},{d}) on branch B. Player 1 selects the larger branch value, which is {answer}.",
			},
			{
				kind:   "ef_spne_entry",
				params: []param{r("f", 1, 100), r("a", 1, 100), r("o", 10, 100), r("delta", 1, 80), r("d", 1, 50)},
				derive: func(p map[string]int) {
					p["e"] = p["o"] + p["delta"]
					del(p, "delta")
				},
				compute: func(p map[string]int) int {
					if p["f"] >= p["a"] {
						return p["o"]
					}
					return p["e"]
				},
				question:    "An incumbent earns {f} by fighting entry and {a} by accommodating it. A potential entrant earns {o} by staying out, {e} by entering if accommodated and loses {d} by entering if fought. Find the entrant's payoff in the subgame-perfect equilibrium.",
				explanation: "If {f} is at least {a} the incumbent credibly fights, so the entrant stays out and earns {o}. Otherwise the incumbent accommodates and the entrant enters for {e}. The subgame-perfect payoff is {answer}.",
			},
		},
	},
	{
		id:    "games.ef.credible_threats",
		label: "Commitment, credible threats and Stackelberg leadership",
		families: [3]family{
			{
				kind:   "ef_cred_stackelberg",
				params: []param{r("c", 1, 100), r("k", 2, 40)},
				derive: func(p map[string]int) {
					p["A"] = p["c"] + 4*p["k"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["A"] - p["c"]) / 4
				},
				question:    "A Stackelberg leader and a follower face inverse demand P = {A} - Q and each has marginal cost {c}. The leader commits first and the follower best responds. Find the follower's equilibrium quantity.",
				explanation: "The follower chooses q2 = ({A}-{c}-q1)/2. The leader chooses q1 = ({A}-{c})/2, so the follower supplies ({A}-{c})/4 = {answer}.",
			},
			{
				kind:   "ef_cred_threat_gain",
				params: []param{r("f", 1, 100), r("a", 1, 100)},
				compute: func(p map[string]int) int {
					return p["f"] - p["a"]
				},
				question:    "An incumbent's payoff from fighting entry is {f} and its payoff from accommodating entry is {a}. Find the incumbent's payoff advantage from fighting rather than accommodating; a nonnegative value makes the fight threat credible.",
				explanation: "The advantage is {f}-{a} = {answer}. The threat is credible precisely when this difference is nonnegative.",
			},
			{
				kind:   "ef_cred_deterrence",
				params: []param{r("M", 100, 1000), r("D", 10, 500), r("C", 10, 400)},
				compute: func(p map[string]int) int {
					return p["M"] - p["D"] - p["C"]
				},
				question:    "An incumbent earns monopoly profit {M} if it deters entry and duopoly profit {D} if entry occurs. Deterrence requires a commitment cost {C}. Find the net gain from deterring entry.",
				explanation: "Deterrence replaces {D} with {M} but costs {C}, so the net gain is {M}-{D}-{C} = {answer}. Deterrence is worthwhile only when this value is nonnegative.",
			},
		},
	},
	{
		id:    "games.ef.finitely_repeated",
		label: "Finitely repeated games and unraveling",
		families: [3]family{
			{
				kind:   "ef_finrep_total",
				params: []param{r("T", 2, 50), r("u", 1, 50)},
				compute: func(p map[string]int) int {
					return p["T"] * p["u"]
				},
				question:    "A stage game is repeated for {T} periods and the stage payoff is {u} in every period. Find the total undiscounted payoff over all periods.",
				explanation: "Total payoff is the per-period payoff times the number of periods, so {T}·{u} = {answer}.",
			},
			{
				kind:   "ef_finrep_unravel",
				params: []param{r("T", 2, 50), r("d", 1, 50), r("c", 1, 50)},
				compute: func(p map[string]int) int {
					return p["T"] * p["d"]
				},
				question:    "A finitely repeated game lasts {T} periods. Mutual cooperation would pay {c} per period, but the stage-game Nash equilibrium pays {d} per period. Find total payoff in the unique subgame-perfect equilibrium.",
				explanation: "Backward induction unravels cooperation from the final period, so the stage Nash outcome {d} is played every period. Over {T} periods total payoff is {T}·{d} = {answer}.",
			},
			{
				kind:   "ef_finrep_last_gain",
				params: []param{r("c", 1, 100), r("g", 1, 80)},
				derive: func(p map[string]int) {
					p["t"] = p["c"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["t"] - p["c"]
				},
				question:    "In the final period of a finitely repeated game cooperation pays {c} and deviating pays {t}. Find the one-period gain from deviating.",
				explanation: "The final period has no continuation value, so the deviation gain is {t}-{c} = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.infinitely_repeated",
		label: "Infinitely repeated games and discounted payoffs",
		families: [3]family{
			{
				kind:   "ef_infrep_pv_const",
				params: []param{r("a", 1, 8), r("delta", 1, 8), r("k", 2, 30)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["u"] = p["k"] * p["delta"]
					del(p, "delta", "k")
				},
				compute: func(p map[string]int) int {
					return p["u"] * p["b"] / (p["b"] - p["a"])
				},
				question:    "An infinitely repeated game has discount factor {a}/{b} and pays a constant stage payoff {u} every period starting now. Find the present value of the infinite payoff stream.",
				explanation: "The geometric series sums to u/(1-delta) = {u}/(1-{a}/{b}) = {u}·{b}/({b}-{a}) = {answer}.",
			},
			{
				kind:   "ef_infrep_continuation",
				params: []param{r("a", 1, 8), r("delta", 1, 8), r("k", 2, 30)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["u"] = p["k"] * p["delta"]
					del(p, "delta", "k")
				},
				compute: func(p map[string]int) int {
					return p["a"] * p["u"] / (p["b"] - p["a"])
				},
				question:    "An infinitely repeated game has discount factor {a}/{b} and a constant stage payoff {u}. The stream starts one period from now rather than today. Find its present value.",
				explanation: "Delaying the stream one period multiplies the usual value by delta, giving delta·u/(1-delta) = ({a}/{b})·{u}/(1-{a}/{b}) = {answer}.",
			},
			{
				kind:   "ef_infrep_alternating",
				params: []param{r("a3", 1, 30), r("b3", 1, 30)},
				derive: func(p map[string]int) {
					p["a"] = 3 * p["a3"]
					p["b"] = 3 * p["b3"]
					del(p, "a3", "b3")
				},
				compute: func(p map[string]int) int {
					return (4*p["a"] + 2*p["b"]) / 3
				},
				question:    "An infinitely repeated game has discount factor 1/2. Payoffs alternate between {a} in odd periods and {b} in even periods, starting with {a} in period 0. Find the present value of the payoff stream.",
				explanation: "Pairing periods gives (a + delta·b)/(1-delta squared) = ({a}+{b}/2)/(3/4) = (4·{a}+2·{b})/3 = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.grim_trigger",
		label: "Trigger strategies and patience thresholds",
		families: [3]family{
			{
				kind:   "ef_grim_threshold",
				params: []param{r("p", 1, 50), r("unit", 1, 8), r("r", 1, 9)},
				derive: func(p map[string]int) {
					delta := p["unit"]
					rem := p["r"]
					p["c"] = p["p"] + (10-rem)*delta
					p["d"] = p["p"] + 10*delta
					del(p, "unit", "r")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["d"] - p["c"]) / (p["d"] - p["p"])
				},
				question:    "In a repeated game cooperation pays {c} per period, a one-period deviation pays {d} and perpetual punishment pays {p} per period. Find the minimum discount factor, expressed as an integer percentage, that sustains cooperation under grim trigger.",
				explanation: "Cooperation is sustainable when c/(1-delta) is at least d + delta·p/(1-delta), equivalently delta is at least (d-c)/(d-p). Here that percentage is 100·({d}-{c})/({d}-{p}) = {answer} percent.",
			},
			{
				kind:   "ef_grim_deviation_value",
				params: []param{r("d", 1, 100), r("k", 2, 30), r("a", 1, 8), r("delta", 1, 8)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["p"] = p["k"] * p["delta"]
					del(p, "k", "delta")
				},
				compute: func(p map[string]int) int {
					return p["d"] + p["a"]*p["p"]/(p["b"]-p["a"])
				},
				question:    "A repeated game has discount factor {a}/{b}. A player deviates today for payoff {d} and then receives punishment payoff {p} in every later period. Find the present value of this deviation plan.",
				explanation: "The value is d + delta·p/(1-delta) = {d} + ({a}/{b})·{p}/(1-{a}/{b}), which simplifies to {answer}.",
			},
			{
				kind:   "ef_grim_net_gain",
				params: []param{r("p", 1, 50), r("gap", 2, 40), r("off", 1, 30)},
				derive: func(p map[string]int) {
					gap := p["gap"]
					p["d"] = p["p"] + gap
					p["c"] = p["p"] + (p["off"] % (gap - 1)) + 1
					del(p, "gap", "off")
				},
				compute: func(p map[string]int) int {
					return p["d"] - 5*p["c"] + 4*p["p"]
				},
				question:    "In a grim trigger game with discount factor 4/5, cooperation pays {c} per period, deviating today pays {d} and punishment pays {p} forever after. Find the net present-value gain of deviating today relative to cooperating forever.",
				explanation: "Cooperating forever is worth 5·{c} and deviating today is worth {d}+4·{p}. Subtracting gives {answer}.",
			},
		},
	},
	{
		id:    "games.ef.folk_theorem",
		label: "Folk theorem for repeated games",
		families: [3]family{
			{
				kind:   "ef_folk_convex_combo",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a"] = 10 * p["x"]
					p["b"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a"] + (100-p["p"])*p["b"]) / 100
				},
				question:    "A feasible payoff for a repeated game is a convex combination that puts weight {p} percent on stage payoff {a} and the remaining weight on {b}. Find the feasible payoff.",
				explanation: "The convex combination is ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "ef_folk_cycle_average",
				params: []param{r("x", 1, 100), r("y", 1, 100), r("z", 1, 100)},
				derive: func(p map[string]int) {
					p["a"] = 3 * p["x"]
					p["b"] = 3 * p["y"]
					p["c"] = 3 * p["z"]
					del(p, "x", "y", "z")
				},
				compute: func(p map[string]int) int {
					return (p["a"] + p["b"] + p["c"]) / 3
				},
				question:    "A repeated game cycles through three stage payoffs {a}, {b} and {c}, spending one third of the time in each. Find the long-run average payoff.",
				explanation: "The long-run average is the equal average of the three payoffs, ({a}+{b}+{c})/3 = {answer}.",
			},
			{
				kind:   "ef_folk_minmax",
				params: []param{r("a", 1, 100), r("b", 1, 100), r("c", 1, 100), r("d", 1, 100)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "A repeated game has the zero-sum stage matrix with row payoffs {a}, {b} in the top row and {c}, {d} in the bottom row. Find player 1's maximin value, the individually rational lower bound in the folk theorem.",
				explanation: "Player 1 guarantees min({a},{b}) in the top row and min({c},{d}) in the bottom row. The maximin value is the larger guarantee, {answer}.",
			},
		},
	},
	{
		id:    "games.ef.rubinstein_bargaining",
		label: "Alternating-offer Rubinstein bargaining",
		families: [3]family{
			{
				kind:   "ef_rub_pie_payoff",
				params: []param{r("idx", 0, 8), r("k", 1, 60)},
				derive: func(p map[string]int) {
					pairs := [][2]int{{1, 3}, {2, 3}, {1, 4}, {3, 7}, {1, 9}, {1, 19}, {7, 13}, {9, 11}, {3, 17}}
					pair := pairs[p["idx"]%len(pairs)]
					p["p"] = pair[0]
					p["q"] = pair[1]
					p["P"] = p["k"] * (pair[0] + pair[1])
					del(p, "idx", "k")
				},
				compute: func(p map[string]int) int {
					return p["P"] * p["q"] / (p["p"] + p["q"])
				},
				question:    "In alternating-offer Rubinstein bargaining both players have discount factor {p}/{q} and bargain over a pie of size {P}. Find the first proposer's equilibrium payoff.",
				explanation: "With equal discount factors the first proposer receives 1/(1+delta) of the pie, which is {q}/({p}+{q}) of {P} and equals {answer}.",
			},
			{
				kind:   "ef_rub_delayed_agreement",
				params: []param{r("k", 1, 4), r("m", 2, 100)},
				derive: func(p map[string]int) {
					p["S"] = p["m"] * ipow(2, p["k"])
					del(p, "m")
				},
				compute: func(p map[string]int) int {
					return p["S"] / ipow(2, p["k"])
				},
				question:    "Bargaining over surplus {S} reaches agreement after {k} periods, and both players discount future payoffs by 1/2 per period. Find the present value of the agreement.",
				explanation: "Discounting {S} by (1/2) to the power k gives {S}/2 to the power k = {answer}.",
			},
			{
				kind:   "ef_rub_breakdown",
				params: []param{r("q", 1, 30), r("k", 2, 40)},
				derive: func(p map[string]int) {
					p["u"] = p["k"] * p["q"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return 100 * p["u"] / p["q"]
				},
				question:    "Bargaining starts with a payoff {u} received today. After each round the process ends with probability {q} percent and otherwise continues to another round with the same undiscounted payoff {u}. Find the expected present value of the payoff stream.",
				explanation: "After each paid round the process survives with probability 1-{q}/100, which acts like a discount factor. The geometric stream is worth u/(q/100) = 100·{u}/{q} = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.behavioral_kuhn",
		label: "Perfect recall and Kuhn's equivalence theorem",
		families: [3]family{
			{
				kind:   "ef_kuhn_pure_count",
				params: []param{r("a", 2, 9), r("h", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["a"], p["h"])
				},
				question:    "A player with perfect recall has {h} information sets and {a} available actions at each. Find the number of pure strategies that Kuhn's equivalence theorem relates to behavior strategies.",
				explanation: "A pure strategy assigns one action to each of the {h} information sets, giving {a} to the power h = {answer} pure strategies.",
			},
			{
				kind:   "ef_kuhn_path_prob",
				params: []param{r("a", 1, 9), r("b", 1, 9), r("c", 1, 9)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["a"]
					p["q"] = 10 * p["b"]
					p["r"] = 10 * p["c"]
					del(p, "a", "b", "c")
				},
				compute: func(p map[string]int) int {
					return p["p"] * p["q"] * p["r"] / 1000
				},
				question:    "A behavioral strategy chooses a particular action at three successive information sets with probabilities {p}, {q} and {r} percent. In 1000 independent playthroughs, find the expected number of playthroughs that follow this exact path.",
				explanation: "The path probability is ({p}/100)·({q}/100)·({r}/100). Multiplying by 1000 gives {answer} expected playthroughs.",
			},
			{
				kind:   "ef_kuhn_behavior_payoff",
				params: []param{r("x", 1, 50), r("y", 1, 50), r("z", 1, 50), r("a10", 1, 9), r("b10", 1, 9)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["a10"]
					p["q"] = 10 * p["b10"]
					p["u1"] = 100 * p["x"]
					p["u2"] = 100 * p["y"]
					p["u3"] = 100 * p["z"]
					del(p, "x", "y", "z", "a10", "b10")
				},
				compute: func(p map[string]int) int {
					cont := (p["q"]*p["u2"] + (100-p["q"])*p["u3"]) / 100
					return (p["p"]*p["u1"] + (100-p["p"])*cont) / 100
				},
				question:    "At the root a player randomizes between an immediate payoff {u1} and a continuation node, choosing the immediate action with probability {p} percent. At the continuation node the player receives {u2} or {u3}, choosing {u2} with probability {q} percent. Find the expected payoff of this behavior strategy.",
				explanation: "The continuation value is ({q}·{u2}+(100-{q})·{u3})/100. Weighting it against {u1} by the root probability {p} gives {answer}.",
			},
		},
	},
}
