package gametheory

var incompleteInfoConcepts = []concept{
	{
		id:    "games.inc.bayesian_games",
		label: "Bayesian games and private types",
		families: [3]family{
			{
				kind:   "inc_bayes_prior_payoff",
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
				question:    "An opponent's private type is high with probability {p} percent and low otherwise. A chosen action pays {a} against the high type and {b} against the low type. Find the action's expected payoff.",
				explanation: "The prior weights the two payoffs, giving ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_bayes_strategy_profiles",
				params: []param{r("t1", 1, 4), r("t2", 1, 4), r("a1", 2, 5), r("a2", 2, 5)},
				compute: func(p map[string]int) int {
					return ipow(p["a1"], p["t1"]) * ipow(p["a2"], p["t2"])
				},
				question:    "In a Bayesian game player 1 has {t1} possible types and {a1} actions, while player 2 has {t2} possible types and {a2} actions. A pure strategy specifies one action for every type. Find the number of pure strategy profiles.",
				explanation: "Player 1 has {a1} to the power t1 type-contingent strategies and player 2 has {a2} to the power t2. Multiplying gives {answer} pure strategy profiles.",
			},
			{
				kind:   "inc_bayes_type_average",
				params: []param{r("n", 2, 9), r("a", 1, 80), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["b"] = 2 * p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["a"] + (p["b"]/2)*(p["n"]-1)
				},
				question:    "A player has {n} equally likely types. An action pays {a} on the first type and the payoff rises by {b} for each successive type. Find the action's ex ante expected payoff.",
				explanation: "Averaging the arithmetic progression of {n} type payoffs gives first term {a} plus half the common difference {b} times {n}-1, which is {answer}.",
			},
		},
	},
	{
		id:    "games.inc.bayes_nash",
		label: "Bayesian Nash equilibrium",
		families: [3]family{
			{
				kind:   "inc_bnash_threshold",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					A_X := p["base1"] + 10*(10-p["k"])
					A_Y := p["base2"] - 10*p["k"]
					B_X := p["base1"]
					B_Y := p["base2"]
					p["AX"], p["AY"], p["BX"], p["BY"] = A_X, A_Y, B_X, B_Y
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["BY"] - p["AY"]) / ((p["AX"] - p["BX"]) + (p["BY"] - p["AY"]))
				},
				question:    "Action A pays {AX} against a high-type opponent and {AY} against a low-type opponent, while action B pays {BX} against the high type and {BY} against the low type. If the opponent is high with probability p percent, find the smallest integer p at which action A is at least as good as action B.",
				explanation: "Equating expected payoffs gives p = 100·({BY}-{AY})/(({AX}-{BX})+({BY}-{AY})) = {answer} percent, the indifference threshold for a Bayesian best response.",
			},
			{
				kind:   "inc_bnash_indiff_payoff",
				params: []param{r("x", 10, 50), r("y", 10, 50), r("k", 1, 9)},
				derive: func(p map[string]int) {
					k, x, y := p["k"], p["x"], p["y"]
					p["AX"] = 10*x + 10*(10-k)
					p["AY"] = 10*y - 10*k
					p["BX"] = 10 * x
					p["BY"] = 10 * y
					del(p, "x", "y", "k")
				},
				compute: func(p map[string]int) int {
					d := (p["AX"] - p["BX"]) + (p["BY"] - p["AY"])
					return ((p["BY"]-p["AY"])*p["AX"] + (p["AX"]-p["BX"])*p["AY"]) / d
				},
				question:    "Action A pays {AX} against a high-type opponent and {AY} against a low-type opponent, while action B pays {BX} against the high type and {BY} against the low type. At the belief that makes the two actions equally attractive, find their common expected payoff.",
				explanation: "The indifference belief makes both actions yield the same expected payoff. Solving the linear indifference condition and substituting back gives {answer}.",
			},
			{
				kind:   "inc_bnash_exante",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["u1"] = 10 * p["x"]
					p["u2"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["u1"] + (100-p["p"])*p["u2"]) / 100
				},
				question:    "In a Bayesian Nash equilibrium player 1 receives {u1} when the state is high and {u2} when the state is low. The high state occurs with probability {p} percent. Find player 1's ex ante expected payoff.",
				explanation: "The ex ante payoff averages the two equilibrium payoffs with the prior weights, giving {answer}.",
			},
		},
	},
	{
		id:    "games.inc.signaling_games",
		label: "Signaling games and Spence education",
		families: [3]family{
			{
				kind:   "inc_sig_mimic_gain",
				params: []param{r("w", 1, 100), r("c", 1, 20), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["w"] - p["c"]*p["e"]
				},
				question:    "In a Spence signaling game the low type gains a wage premium {w} by mimicking the high type. Mimicking requires {e} units of education at cost {c} per unit for the low type. Find the low type's net gain from mimicking.",
				explanation: "Mimicking costs {c}·{e} and raises wages by {w}, so the net gain is {w}-{c}·{e} = {answer}. Separation requires this gain to be nonpositive.",
			},
			{
				kind:   "inc_sig_separating_payoff",
				params: []param{r("w", 200, 800), r("c", 1, 15), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["w"] - p["c"]*p["e"]
				},
				question:    "A high-type worker separates by obtaining {e} units of education that cost {c} per unit, and then receives wage {w}. Find the high type's separating payoff.",
				explanation: "The separating payoff is the wage minus education cost, {w}-{c}·{e} = {answer}.",
			},
			{
				kind:   "inc_sig_min_education",
				params: []param{r("c", 2, 40), r("e", 1, 30)},
				derive: func(p map[string]int) {
					p["w"] = p["c"] * p["e"]
					del(p, "e")
				},
				compute: func(p map[string]int) int {
					return p["w"] / p["c"]
				},
				question:    "The low type's education cost is {c} per unit and the wage premium from separation is {w}. Find the minimum integer education level at which the low type's total education cost is at least the wage premium.",
				explanation: "The low type is deterred from mimicking when {c} times the education level is at least {w}. The minimum integer level is {w}/{c} = {answer}.",
			},
		},
	},
	{
		id:    "games.inc.perfect_bayesian",
		label: "Perfect Bayesian equilibrium and belief updating",
		families: [3]family{
			{
				kind:   "inc_pbe_posterior",
				params: []param{r("idx", 0, 11), r("m", 1, 30)},
				derive: func(p map[string]int) {
					pairs := [][2]int{{1, 3}, {1, 4}, {2, 3}, {3, 2}, {1, 1}, {3, 1}, {4, 1}, {7, 3}, {3, 7}, {9, 1}, {17, 3}, {13, 7}}
					pair := pairs[p["idx"]%len(pairs)]
					p["h"] = pair[0] * p["m"]
					p["l"] = pair[1] * p["m"]
					del(p, "idx", "m")
				},
				compute: func(p map[string]int) int {
					return 100 * p["h"] / (p["h"] + p["l"])
				},
				question:    "In a signaling game {h} high-type senders and {l} low-type senders choose the same observed signal. By Bayes' rule, find the posterior probability in percent that a sender who chose the signal is the high type.",
				explanation: "The high type makes up {h} of the {h}+{l} signalers, so the posterior percentage is 100·{h}/({h}+{l}) = {answer} percent.",
			},
			{
				kind:   "inc_pbe_belief_payoff",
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
				question:    "After observing a signal, a receiver believes with probability {p} percent that the sender is the high type. The receiver's chosen action pays {a} against the high type and {b} against the low type. Find the action's expected payoff under this belief.",
				explanation: "Bayes-consistent expected payoff uses the posterior weights, giving ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_pbe_threshold_belief",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					p["A1"] = p["base1"] + 10*(10-p["k"])
					p["A2"] = p["base2"] - 10*p["k"]
					p["B1"] = p["base1"]
					p["B2"] = p["base2"]
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["B2"] - p["A2"]) / ((p["A1"] - p["B1"]) + (p["B2"] - p["A2"]))
				},
				question:    "Action A pays {A1} if the sender is high and {A2} if low, while action B pays {B1} if high and {B2} if low. Find the smallest integer posterior probability in percent on the high type for which action A is sequentially rational against action B.",
				explanation: "Setting the expected payoff of A equal to that of B gives the threshold 100·({B2}-{A2})/(({A1}-{B1})+({B2}-{A2})) = {answer} percent.",
			},
		},
	},
	{
		id:    "games.inc.separating_pooling",
		label: "Separating, pooling and hybrid signaling equilibria",
		families: [3]family{
			{
				kind:   "inc_sp_separating_net",
				params: []param{r("wH", 200, 600), r("wL", 50, 300), r("cH", 1, 15), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["wH"] - p["cH"]*p["e"] - p["wL"]
				},
				question:    "In a signaling game the high type earns wage {wH} by acquiring {e} units of education at cost {cH} per unit, while the low type pools at wage {wL}. Find the high type's net advantage from separating over pooling.",
				explanation: "Separating pays {wH}-{cH}·{e}, and pooling pays {wL}. The net advantage is {answer}.",
			},
			{
				kind:   "inc_sp_pooling_wage",
				params: []param{r("p10", 1, 9), r("x", 1, 60), r("y", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["wH"] = 10 * p["x"]
					p["wL"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["wH"] + (100-p["p"])*p["wL"]) / 100
				},
				question:    "A worker is the high type with prior probability {p} percent. Under pooling, employers pay the high type's productivity {wH} and the low type's productivity {wL} on average. Find the pooling wage.",
				explanation: "The pooling wage is the prior-weighted average of the two productivities, ({p}·{wH}+(100-{p})·{wL})/100 = {answer}.",
			},
			{
				kind:   "inc_sp_max_separating_edu",
				params: []param{r("wL", 100, 500), r("cL", 1, 20), r("e", 1, 25)},
				derive: func(p map[string]int) {
					p["wH"] = p["wL"] + 2*p["cL"]*p["e"]
					del(p, "e")
				},
				compute: func(p map[string]int) int {
					return (p["wH"] - p["wL"]) / (2 * p["cL"])
				},
				question:    "High and low types are equally likely, high types produce {wH} and low types produce {wL}. The low type's education cost is {cL} per unit. Find the minimum integer education level that stops the low type from mimicking the separating wage.",
				explanation: "The pooling wage is ({wH}+{wL})/2, so deterring mimicry needs {cL}·e at least {wH}-({wH}+{wL})/2. Solving gives e = ({wH}-{wL})/(2·{cL}) = {answer}.",
			},
		},
	},
	{
		id:    "games.inc.cheap_talk",
		label: "Cheap talk and Crawford-Sobel partitions",
		families: [3]family{
			{
				kind:   "inc_ct_partitions",
				params: []param{r("k", 2, 10), r("d", 0, 20)},
				derive: func(p map[string]int) {
					p["m"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return choose(p["m"]-1, p["k"]-1)
				},
				question:    "A cheap-talk sender partitions {m} ordered states into {k} nonempty contiguous intervals. Find the number of distinct partitions that can serve as a message rule.",
				explanation: "A partition into {k} nonempty intervals is fixed by choosing {k}-1 of the {m}-1 gaps between states, so the count is {answer}.",
			},
			{
				kind:   "inc_ct_babbling_payoff",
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
				question:    "Under babbling tautology the receiver ignores the sender's message and fixes one action. That action pays {a} in state 1 and {b} in state 2, and state 1 occurs with probability {p} percent. Find the receiver's expected payoff.",
				explanation: "With no information transmission the receiver's payoff is the prior average ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_ct_value_info",
				params: []param{r("x", 1, 100), r("y", 1, 100), r("b", 1, 100)},
				derive: func(p map[string]int) {
					p["u1"] = 2 * (p["b"] + p["x"])
					p["u2"] = 2 * p["y"]
					del(p, "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["u1"]+p["u2"])/2 - p["b"]
				},
				question:    "A two-state cheap-talk game has equally likely states. Full information lets the receiver earn {u1} in state 1 and {u2} in state 2, while a babbling equilibrium yields {b} in either state. Find the value of full information over babbling.",
				explanation: "Full information is worth the average of the two state payoffs, ({u1}+{u2})/2. Subtracting the babbling payoff {b} gives {answer}.",
			},
		},
	},
	{
		id:    "games.inc.screening_selection",
		label: "Screening menus and adverse selection",
		families: [3]family{
			{
				kind:   "inc_screen_expected_value",
				params: []param{r("p10", 1, 9), r("x", 1, 60), r("y", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["vH"] = 10 * p["x"]
					p["vL"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["vH"] + (100-p["p"])*p["vL"]) / 100
				},
				question:    "In a market with adverse selection, a fraction {p} percent of units are high quality worth {vH} each and the rest are low quality worth {vL} each. Find the expected value of a randomly chosen unit.",
				explanation: "Buyers value the random unit at the prior-weighted average ({p}·{vH}+(100-{p})·{vL})/100 = {answer}.",
			},
			{
				kind:   "inc_screen_surplus",
				params: []param{r("p", 1, 150), r("d", 1, 80)},
				derive: func(p map[string]int) {
					p["v"] = p["p"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["p"]
				},
				question:    "A screening menu offers a bundle that a buyer values at {v} for price {p}. Find the buyer's surplus from accepting this bundle.",
				explanation: "Surplus is value minus price, {v}-{p} = {answer}.",
			},
			{
				kind:   "inc_screen_min_high_fraction",
				params: []param{r("vL", 10, 90), r("d", 1, 10), r("k", 1, 9)},
				derive: func(p map[string]int) {
					p["vH"] = p["vL"] + 10*p["d"]
					p["T"] = p["vL"] + p["d"]*p["k"]
					del(p, "d", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["T"] - p["vL"]) / (p["vH"] - p["vL"])
				},
				question:    "High-quality units are worth {vH} and low-quality units are worth {vL}. A buyer requires expected value at least {T}. Find the minimum integer percentage of high-quality units needed.",
				explanation: "Expected value is p·{vH}+(1-p)·{vL} with p a fraction. Solving for the threshold percentage gives 100·({T}-{vL})/({vH}-{vL}) = {answer} percent.",
			},
		},
	},
	{
		id:    "games.inc.moral_hazard",
		label: "Moral hazard and hidden-action contracts",
		families: [3]family{
			{
				kind:   "inc_mh_min_bonus",
				params: []param{r("pL", 10, 30), r("d10", 1, 6), r("cL", 1, 50), r("b0", 1, 40)},
				derive: func(p map[string]int) {
					delta := 10 * p["d10"]
					p["pH"] = p["pL"] + delta
					p["cH"] = p["cL"] + p["d10"]*p["b0"]
					del(p, "d10", "b0")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["cH"] - p["cL"]) / (p["pH"] - p["pL"])
				},
				question:    "An agent succeeds with probability {pL} percent under low effort and {pH} percent under high effort. Effort costs are {cL} for low effort and {cH} for high effort. A bonus is paid only on success. Find the minimum integer bonus that makes high effort incentive compatible.",
				explanation: "Incentive compatibility requires ({pH}-{pL})·bonus/100 to be at least {cH}-{cL}. Solving gives bonus = {answer}.",
			},
			{
				kind:   "inc_mh_principal_profit",
				params: []param{r("p10", 1, 9), r("b", 1, 200), r("x", 1, 100)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["V"] = p["b"] + 10*p["x"]
					del(p, "p10", "x")
				},
				compute: func(p map[string]int) int {
					return p["p"] * (p["V"] - p["b"]) / 100
				},
				question:    "A project pays {V} on success and succeeds with probability {p} percent. The principal pays the agent a bonus {b} only on success and pays nothing on failure. Find the principal's expected profit.",
				explanation: "On success the principal keeps {V}-{b}, and success occurs with probability {p} percent. Expected profit is {answer}.",
			},
			{
				kind:   "inc_mh_agent_rent",
				params: []param{r("p10", 1, 8), r("b0", 2, 40), r("off", 1, 100)},
				derive: func(p map[string]int) {
					basePay := p["p10"] * p["b0"]
					rent := (p["off"] % (basePay - 1)) + 1
					p["p"] = 10 * p["p10"]
					p["B"] = 10 * p["b0"]
					p["cH"] = basePay - rent
					del(p, "p10", "b0", "off")
				},
				compute: func(p map[string]int) int {
					return p["p"]*p["B"]/100 - p["cH"]
				},
				question:    "Under a bonus contract the agent succeeds with probability {p} percent and receives bonus {B} only on success. High effort costs the agent {cH}. Find the agent's expected utility from accepting the contract and exerting high effort.",
				explanation: "Expected bonus is {p} percent of {B}, which equals {p}·{B}/100. Subtracting the effort cost {cH} gives the expected utility {answer}.",
			},
		},
	},
	{
		id:    "games.inc.global_games",
		label: "Global games and equilibrium selection",
		families: [3]family{
			{
				kind:   "inc_gg_attack_threshold",
				params: []param{r("c", 1, 300), r("o", 1, 200)},
				compute: func(p map[string]int) int {
					return p["c"] + p["o"] + 1
				},
				question:    "In a coordination game with state theta, attacking pays theta minus {c} while staying out pays {o}. Find the smallest integer state theta at which attacking is strictly better than staying out.",
				explanation: "Attacking is strictly better when theta-{c} exceeds {o}, so theta must exceed {c}+{o}. The smallest integer state satisfying this is {answer}.",
			},
			{
				kind:   "inc_gg_posterior_mean",
				params: []param{r("a", 1, 300), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + 2*p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return (p["a"] + p["b"]) / 2
				},
				question:    "In a global game a player's posterior belief about the fundamental state is uniform on the interval from {a} to {b}. Find the posterior mean.",
				explanation: "The mean of a uniform distribution on an interval is its midpoint, ({a}+{b})/2 = {answer}.",
			},
			{
				kind:   "inc_gg_signal_mean",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["s"] = 10 * p["x"]
					p["mu"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["s"] + (100-p["p"])*p["mu"]) / 100
				},
				question:    "A player's posterior belief about the fundamental is a weighted average of a private signal {s} and a prior mean {mu}, with weight {p} percent on the signal. Find the posterior mean.",
				explanation: "The posterior mean is {p} percent of {s} plus the remaining weight on {mu}, which equals {answer}.",
			},
		},
	},
	{
		id:    "games.inc.reputation_incomplete",
		label: "Reputation building under incomplete information",
		families: [3]family{
			{
				kind:   "inc_rep_survival_count",
				params: []param{r("c10", 1, 9), r("q10", 1, 9), r("n", 2, 3)},
				derive: func(p map[string]int) {
					p["C"] = 1000 * p["c10"]
					p["q"] = 10 * p["q10"]
					del(p, "c10", "q10")
				},
				compute: func(p map[string]int) int {
					if p["n"] == 2 {
						return p["C"] * p["q"] * p["q"] / 10000
					}
					return p["C"] * p["q"] * p["q"] * p["q"] / 1000000
				},
				question:    "A firm has a tough reputation in {C} independent chains. Each period preserves that reputation with probability {q} percent, independently across periods. Find the expected number of chains that still have the reputation after {n} periods.",
				explanation: "Each chain survives {n} periods with probability ({q}/100) to the power n. Multiplying by {C} chains gives {answer} expected survivors.",
			},
			{
				kind:   "inc_rep_mimic_gain",
				params: []param{r("k", 1, 30), r("e", 1, 100), r("g", 1, 80)},
				derive: func(p map[string]int) {
					p["d"] = p["e"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["k"] * (p["d"] - p["e"])
				},
				question:    "A normal-type incumbent mimics a tough type for {k} early periods. Each mimicry period earns deterrence payoff {d} instead of entry payoff {e}. Find the total gain from mimicking over those periods.",
				explanation: "Each of the {k} periods gains {d}-{e}, so the total gain is {k}·({d}-{e}) = {answer}.",
			},
			{
				kind:   "inc_rep_value",
				params: []param{r("q10", 1, 9), r("x", 1, 100), r("C", 1, 1000)},
				derive: func(p map[string]int) {
					p["q"] = 10 * p["q10"]
					p["B"] = 10 * p["x"]
					del(p, "q10", "x")
				},
				compute: func(p map[string]int) int {
					return p["q"]*p["B"]/100 - p["C"]
				},
				question:    "Building a reputation costs an incumbent {C} and produces a deterrence benefit {B} with probability {q} percent. Find the expected net value of investing in reputation.",
				explanation: "Expected benefit is {q} percent of {B}. Subtracting the cost {C} gives the net value {answer}.",
			},
		},
	},
}
