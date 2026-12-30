package gametheory

var mechanismsConcepts = []concept{
	{
		id:    "games.mech.social_choice",
		label: "Social choice rules and Condorcet paradox",
		families: [3]family{
			{
				kind:   "mech_sc_pairwise_count",
				params: []param{r("m", 3, 150)},
				compute: func(p map[string]int) int {
					return choose(p["m"], 2)
				},
				question:    "A social choice problem has {m} alternatives. Find the number of unordered pairwise majority contests that must be resolved.",
				explanation: "Every unordered pair of alternatives gives one pairwise contest, so the count is {m}·({m}-1)/2 = {answer}.",
			},
			{
				kind:   "mech_sc_borda_points",
				params: []param{r("r", 1, 100), r("d", 0, 50)},
				derive: func(p map[string]int) {
					p["m"] = p["r"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["m"] - p["r"]
				},
				question:    "In a Borda count election with {m} candidates, the candidate ranked at position {r} counting from 1 receives points equal to the number of candidates below it. Find its Borda score.",
				explanation: "The first-ranked candidate receives {m}-1 points and the score falls by one per rank. At position {r} the score is {m}-{r} = {answer}.",
			},
			{
				kind:   "mech_sc_pairwise_margin",
				params: []param{r("a", 5, 44), r("b", 5, 44)},
				derive: func(p map[string]int) {
					p["c"] = 100 - p["a"] - p["b"]
				},
				compute: func(p map[string]int) int {
					return p["a"] + p["c"] - p["b"]
				},
				question:    "In a three-alternative election, {a} percent of voters rank A over B over C, {b} percent rank B over C over A and {c} percent rank C over A over B. Find A's pairwise majority margin over B in percentage points.",
				explanation: "Voters of the first and third types prefer A to B, totaling {a}+{c} percent, while {b} percent prefer B to A. The margin is {a}+{c}-{b} = {answer} percentage points.",
			},
		},
	},
	{
		id:    "games.mech.arrow_impossibility",
		label: "Arrow's impossibility theorem",
		families: [3]family{
			{
				kind:   "mech_arrow_pairwise_checks",
				params: []param{r("m", 3, 500)},
				compute: func(p map[string]int) int {
					return p["m"] * (p["m"] - 1)
				},
				question:    "Arrow's independence of irrelevant alternatives axiom constrains how the social ranking of each pair of alternatives depends on individual rankings. With {m} alternatives, find the number of ordered pairs of distinct alternatives subject to this axiom.",
				explanation: "Each of the {m} alternatives can be paired with any of the other {m}-1 in order, so the count is {m}·({m}-1) = {answer}.",
			},
			{
				kind:   "mech_arrow_rank_position_count",
				params: []param{r("m", 3, 12), r("r", 1, 12)},
				derive: func(p map[string]int) {
					if p["r"] > p["m"] {
						p["r"] = p["m"]
					}
				},
				compute: func(p map[string]int) int {
					return fact(p["m"] - 1)
				},
				question:    "Among all strict rankings of {m} alternatives, find the number that place a designated alternative at rank {r} counting from the top.",
				explanation: "Fixing the designated alternative at rank {r} leaves the remaining {m}-1 alternatives to be ordered arbitrarily, giving ({m}-1)! = {answer} rankings.",
			},
			{
				kind:   "mech_arrow_dictators",
				params: []param{r("n", 2, 500)},
				compute: func(p map[string]int) int {
					return p["n"]
				},
				question:    "Arrow's theorem says that with at least three alternatives a social welfare function satisfying unanimity and independence of irrelevant alternatives must be dictatorial. With {n} voters, find the number of dictatorial social welfare functions obtainable by choosing one voter as dictator.",
				explanation: "Each possible choice of dictator among the {n} voters defines one dictatorial social welfare function, so there are {answer} such functions.",
			},
		},
	},
	{
		id:    "games.mech.gibbard_satterthwaite",
		label: "Strategy-proofness and Gibbard-Satterthwaite",
		families: [3]family{
			{
				kind:   "mech_gs_dictators",
				params: []param{r("n", 2, 400)},
				compute: func(p map[string]int) int {
					return p["n"]
				},
				question:    "Gibbard-Satterthwaite says an onto strategy-proof social choice function with at least three outcomes must be dictatorial. With {n} voters, find the number of dictatorial social choice functions available.",
				explanation: "One dictatorial rule exists for each possible dictator among the {n} voters, giving {answer} rules.",
			},
			{
				kind:   "mech_gs_coalitions",
				params: []param{r("n", 5, 100), r("k", 1, 4)},
				compute: func(p map[string]int) int {
					return choose(p["n"], p["k"])
				},
				question:    "A coalition of {k} voters among {n} voters coordinates a profitable misreport. Find the number of possible coalitions of that size.",
				explanation: "Choosing {k} voters from {n} without regard to order gives the binomial coefficient {answer}.",
			},
			{
				kind:   "mech_gs_manip_gain",
				params: []param{r("u", 1, 200), r("g", 0, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["u"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["u"]
				},
				question:    "A voter obtains utility {u} by reporting truthfully and utility {v} by submitting a manipulative report. Find the utility gain from manipulation.",
				explanation: "The gain is the manipulated utility minus the truthful utility, {v}-{u} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.revelation_principle",
		label: "Direct mechanisms and the revelation principle",
		families: [3]family{
			{
				kind:   "mech_rev_type_profiles",
				params: []param{r("n", 2, 5), r("T", 2, 50)},
				compute: func(p map[string]int) int {
					return ipow(p["T"], p["n"])
				},
				question:    "In a direct mechanism {n} agents each report one of {T} possible types. Find the number of type profiles the mechanism must handle.",
				explanation: "Each of the {n} agents independently reports one of {T} types, giving {T} to the power n = {answer} type profiles.",
			},
			{
				kind:   "mech_rev_ic_constraints",
				params: []param{r("n", 2, 8), r("T", 2, 30)},
				compute: func(p map[string]int) int {
					return p["n"] * p["T"] * (p["T"] - 1)
				},
				question:    "In a direct mechanism with {n} agents, each agent has {T} possible types and can misreport any of the other {T}-1 types. Find the total number of ex post incentive-compatibility comparisons.",
				explanation: "Each agent has {T} truthful types with {T}-1 alternative misreports each, giving {T}·({T}-1) comparisons per agent and {n}·{T}·({T}-1) = {answer} overall.",
			},
			{
				kind:   "mech_rev_expected_utility",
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
				question:    "A direct mechanism gives an agent utility {u1} in state 1 and {u2} in state 2, where state 1 occurs with probability {p} percent. Find the agent's expected utility from truthful reporting.",
				explanation: "Expected utility is the probability-weighted average ({p}·{u1}+(100-{p})·{u2})/100 = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.vickrey_second_price",
		label: "Second-price Vickrey and ascending English auctions",
		families: [3]family{
			{
				kind:   "mech_vickrey_payment",
				params: []param{r("n", 2, 50), r("s", 1, 500), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["h"] = p["s"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["s"]
				},
				question:    "A second-price sealed-bid auction has {n} bidders. The highest bid is {h} and the second-highest bid is {s}. Find the price paid by the winner.",
				explanation: "In a second-price auction the winner pays the second-highest bid, which here is {answer}.",
			},
			{
				kind:   "mech_vickrey_surplus",
				params: []param{r("v", 1, 500), r("r", 1, 500)},
				compute: func(p map[string]int) int {
					return maxInt(0, p["v"]-p["r"])
				},
				question:    "A bidder values an item at {v} and the highest competing bid from rivals is {r} in a second-price auction. Find the bidder's surplus from bidding truthfully.",
				explanation: "The bidder wins only when its value exceeds {r} and then pays {r}. The truthful surplus is max(0,{v}-{r}) = {answer}.",
			},
			{
				kind:   "mech_vickrey_next_bid",
				params: []param{r("r", 1, 300), r("d", 1, 100), r("gap", 1, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["r"] + p["d"] + p["gap"]
					del(p, "gap")
				},
				compute: func(p map[string]int) int {
					return p["r"] + p["d"]
				},
				question:    "In an ascending English auction the standing bid is {r} and the required increment is {d}. A bidder values the item at {v}. Find the next bid that lets the bidder lead while staying within value.",
				explanation: "The next allowable bid is the standing bid plus the increment, {r}+{d} = {answer}. Since this is below the value {v}, the bidder is willing to place it.",
			},
		},
	},
	{
		id:    "games.mech.first_price_dutch",
		label: "First-price sealed-bid and Dutch auctions",
		families: [3]family{
			{
				kind:   "mech_fpd_uniform_bid",
				params: []param{r("n", 2, 10), r("k", 1, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["k"] * p["n"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["n"] - 1) * p["v"] / p["n"]
				},
				question:    "A first-price auction has {n} bidders whose values are independent and uniform on the interval from 0 to 1000. One bidder has value {v}. Find the symmetric equilibrium bid.",
				explanation: "With uniform values the symmetric first-price equilibrium bid is (n-1)/n times value. Here that is ({n}-1)/{n}·{v} = {answer}.",
			},
			{
				kind:   "mech_fpd_surplus",
				params: []param{r("b", 1, 500), r("d", 1, 500)},
				derive: func(p map[string]int) {
					p["v"] = p["b"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["b"]
				},
				question:    "A bidder with value {v} wins a first-price auction with bid {b}. Find the winner's surplus.",
				explanation: "In a first-price auction the winner pays its own bid, so surplus is {v}-{b} = {answer}.",
			},
			{
				kind:   "mech_fpd_dutch_price",
				params: []param{r("d", 1, 50), r("t", 1, 20), r("m", 1, 100)},
				derive: func(p map[string]int) {
					p["P"] = p["d"]*p["t"] + p["m"]
					del(p, "m")
				},
				compute: func(p map[string]int) int {
					return p["P"] - p["d"]*p["t"]
				},
				question:    "A Dutch auction clock starts at price {P} and falls by {d} per second. Find the clock price after {t} seconds.",
				explanation: "The clock loses {d} for each of {t} seconds, so the price is {P}-{d}·{t} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.revenue_equivalence",
		label: "Revenue equivalence theorem",
		families: [3]family{
			{
				kind:   "mech_rev_uniform_revenue",
				params: []param{r("n", 2, 12), r("k", 2, 50)},
				derive: func(p map[string]int) {
					p["V"] = p["k"] * (p["n"] + 1)
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["n"] - 1) * p["V"] / (p["n"] + 1)
				},
				question:    "A seller runs a symmetric independent private values auction with {n} bidders whose values are uniform on the interval from 0 to {V}. Find the expected revenue of the efficient auction guaranteed by revenue equivalence.",
				explanation: "Expected revenue with {n} bidders and uniform values on [0,{V}] is {V}·({n}-1)/({n}+1), which equals {answer}.",
			},
			{
				kind:   "mech_reveq_utility",
				params: []param{r("p10", 1, 9), r("x", 2, 50), r("off", 1, 100)},
				derive: func(p map[string]int) {
					baseVal := p["p10"] * p["x"]
					rent := (p["off"] % (baseVal - 1)) + 1
					p["p"] = 10 * p["p10"]
					p["v"] = 10 * p["x"]
					p["m"] = baseVal - rent
					del(p, "p10", "x", "off")
				},
				compute: func(p map[string]int) int {
					return p["p"]*p["v"]/100 - p["m"]
				},
				question:    "In a symmetric auction a bidder with value {v} wins with probability {p} percent and has expected payment {m}. Find the bidder's expected utility.",
				explanation: "Expected value received is {p} percent of {v}, and subtracting expected payment {m} gives {answer}.",
			},
			{
				kind:   "mech_rev_reserve_payment",
				params: []param{r("s", 1, 500), r("r", 1, 500), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["h"] = maxInt(p["r"], p["s"]) + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return maxInt(p["r"], p["s"])
				},
				question:    "A second-price auction has reserve price {r}. The highest bid is {h} and the second-highest bid is {s}. Find the price paid by the winner.",
				explanation: "The winner pays the larger of the reserve price and the second-highest bid, which is max({r},{s}) = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.myerson_optimal",
		label: "Virtual valuations and Myerson optimal auctions",
		families: [3]family{
			{
				kind:   "mech_myerson_virtual",
				params: []param{r("v", 1, 200), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["V"] = p["v"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return 2*p["v"] - p["V"]
				},
				question:    "For a bidder whose value is uniform on the interval from 0 to {V}, the virtual valuation is 2v-{V}. Find the virtual valuation at value v={v}.",
				explanation: "Substituting v={v} into 2v-{V} gives {answer}. A negative value means the bidder is below the reserve threshold.",
			},
			{
				kind:   "mech_myerson_reserve",
				params: []param{r("r", 1, 200), r("n", 2, 50)},
				derive: func(p map[string]int) {
					p["V"] = 2 * p["r"]
					del(p, "r")
				},
				compute: func(p map[string]int) int {
					return p["V"] / 2
				},
				question:    "An auction has {n} bidders whose values are independent and uniform on the interval from 0 to {V}. Find the Myerson optimal reserve price.",
				explanation: "For uniform values on [0,{V}] the virtual valuation 2v-{V} is zero at v={V}/2. Because the distribution is regular this reserve is optimal for any number of bidders, so it is {answer}.",
			},
			{
				kind:   "mech_myerson_virtual_reserve",
				params: []param{r("r", 1, 200), r("d", 1, 100)},
				derive: func(p map[string]int) {
					p["V"] = 2 * p["r"]
					p["v"] = p["r"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return 2*p["v"] - p["V"]
				},
				question:    "For values uniform on [0,{V}] the Myerson optimal reserve is {r} and the virtual valuation is 2v-{V}. Find the virtual valuation at value v={v}.",
				explanation: "Since {v} exceeds the reserve {r}, the virtual valuation is positive. Substituting gives 2·{v}-{V} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.vcg_mechanisms",
		label: "Vickrey-Clarke-Groves mechanisms",
		families: [3]family{
			{
				kind:   "mech_vcg_allocation_welfare",
				params: []param{r("a1", 1, 300), r("a2", 1, 300), r("b1", 1, 300), r("b2", 1, 300)},
				compute: func(p map[string]int) int {
					return maxInt(p["a1"]+p["b2"], p["a2"]+p["b1"])
				},
				question:    "Two bidders must each receive one of two items. Bidder A values item 1 at {a1} and item 2 at {a2}; bidder B values item 1 at {b1} and item 2 at {b2}. Find the total welfare of the welfare-maximizing assignment.",
				explanation: "Giving item 1 to A and item 2 to B yields {a1}+{b2}, while swapping yields {a2}+{b1}. The efficient welfare is the larger value, {answer}.",
			},
			{
				kind:   "mech_vcg_payment",
				params: []param{r("b1", 1, 300), r("b2", 50, 300), r("d1", 1, 100), r("d2", 1, 40)},
				derive: func(p map[string]int) {
					p["a1"] = p["b1"] + p["d1"]
					p["a2"] = p["b2"] - p["d2"]
					del(p, "d1", "d2")
				},
				compute: func(p map[string]int) int {
					return maxInt(p["b1"], p["b2"]) - p["b2"]
				},
				question:    "Bidder A values item 1 at {a1} and item 2 at {a2}; bidder B values item 1 at {b1} and item 2 at {b2}. In the efficient assignment A receives item 1 and B receives item 2. Find A's Vickrey-Clarke-Groves payment.",
				explanation: "Without A, B would take the better of items 1 and 2, worth max({b1},{b2}). With A present B receives item 2 worth {b2}. A's payment is the externality max({b1},{b2})-{b2} = {answer}.",
			},
			{
				kind:   "mech_vcg_pivotal_payment",
				params: []param{r("s", 1, 300), r("gap", 1, 100), r("extra", 1, 100)},
				derive: func(p map[string]int) {
					p["C"] = p["s"] + p["gap"]
					p["v"] = p["gap"] + p["extra"]
					del(p, "gap", "extra")
				},
				compute: func(p map[string]int) int {
					return p["C"] - p["s"]
				},
				question:    "A public project costs {C}. Agent i values the project at {v}, while all other agents together value it at {s}. Project passage depends on agent i's report. Find agent i's pivotal Vickrey-Clarke-Groves payment.",
				explanation: "Without agent i the project fails and the net surplus of others is zero. With agent i the project passes and the net surplus of others is {s}-{C}. The externality payment is {C}-{s} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.budget_balance_ms",
		label: "Myerson-Satterthwaite bilateral trade impossibility",
		families: [3]family{
			{
				kind:   "mech_ms_gains_trade",
				params: []param{r("s", 1, 400), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["b"] = p["s"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] - p["s"]
				},
				question:    "A buyer values an object at {b} and the seller's cost of parting with it is {s}. Find the total gains from trade when trade occurs.",
				explanation: "Total surplus from trade is buyer value minus seller cost, {b}-{s} = {answer}.",
			},
			{
				kind:   "mech_ms_split_surplus",
				params: []param{r("s", 1, 300), r("m", 1, 100), r("d", 1, 100)},
				derive: func(p map[string]int) {
					p["p"] = p["s"] + p["m"]
					p["b"] = p["p"] + p["d"]
					del(p, "m", "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] - p["p"]
				},
				question:    "A buyer values an object at {b}, the seller's cost is {s} and they agree to trade at price {p}. Find the buyer's surplus from trade.",
				explanation: "Buyer surplus is value minus price, {b}-{p} = {answer}. The seller receives the remaining part of the total surplus.",
			},
			{
				kind:   "mech_ms_expected_gains",
				params: []param{r("k", 1, 500)},
				derive: func(p map[string]int) {
					p["V"] = 6 * p["k"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return p["V"] / 6
				},
				question:    "A buyer's value and a seller's cost are independent uniform random variables on the interval from 0 to {V}. Find the expected gains from trade E[max(buyer value - seller cost, 0)].",
				explanation: "Integrating the positive part of the difference of two independent uniform variables on [0,{V}] gives {V}/6 = {answer}.",
			},
		},
	},
}
