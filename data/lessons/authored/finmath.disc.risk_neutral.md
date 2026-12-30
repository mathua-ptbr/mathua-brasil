# Risk-neutral probability and martingale pricing

Risk-neutral pricing discounts expected payoffs under a probability measure chosen so that every traded price divided by the numeraire is a martingale. This measure is not a forecast of real-world probabilities; it is a no-arbitrage pricing device that exists when there is no arbitrage and is unique when the market is complete.

## Risk-neutral probability and martingale pricing: definition and assumptions

Let $\mathbb{P}$ be the physical probability measure and $\mathbb{Q}$ a risk-neutral probability measure equivalent to $\mathbb{P}$ on the same state space. In a discrete one-period model with risk-free gross return $1+r>0$, $\mathbb{Q}$ satisfies the martingale condition
$$\frac{S_0}{1}=\mathbb{E}^{\mathbb{Q}}\left[\frac{S_1}{1+r}\right],$$
or equivalently $\mathbb{E}^{\mathbb{Q}}[S_1]=S_0(1+r)$. More generally, the price at time zero of any claim with payoff $V_T$ is
$$V_0=\frac{1}{(1+r)^T}\mathbb{E}^{\mathbb{Q}}[V_T].$$
For a digital claim paying one dollar only in the up state, the price is $q_{\uparrow}/(1+r)$, where $q_{\uparrow}=\mathbb{Q}(\text{up})$. The measure assigns positive probability to every reachable state because it is equivalent to the physical measure and state prices are strictly positive. In a complete two-state market with stock states $S_u>S_0(1+r)>S_d$, the probability is uniquely
$$q_{\uparrow}=\frac{S_0(1+r)-S_d}{S_u-S_d}.$$
In an incomplete market many equivalent risk-neutral measures may exist and none is selected by no-arbitrage alone. The formulas assume frictionless markets, no arbitrage, constant known risk-free rate and self-financing strategies.

## Risk-neutral probability and martingale pricing: derivation and core formulas

The martingale condition for the stock gives one linear equation in the unknown up probability $q$: $qS_u+(1-q)S_d=S_0(1+r)$. Solving yields $q=(S_0(1+r)-S_d)/(S_u-S_d)$. A general claim can be replicated in the complete two-state market by $\Delta$ shares and a bond position, and its cost was shown to equal $[qV_u+(1-q)V_d]/(1+r)$, which is exactly the $\mathbb{Q}$-expectation of the discounted payoff. The no-arbitrage argument extends this pricing rule to all claims: if the market price differed from the $\mathbb{Q}$-expectation, trading against the replicating portfolio would produce a riskless profit. For a digital paying one unit in the up state and zero in the down state, $\mathbb{E}^{\mathbb{Q}}[V_1]=q\cdot 1+(1-q)\cdot 0=q$, so discounting gives $q/(1+r)$. Changing the numeraire rescales prices but preserves the martingale property under the corresponding equivalent measure.

## Risk-neutral probability and martingale pricing: worked example and boundary cases

Take a stock at $S_0=100$ with one-step up price 120, down price 90 and risk-free rate 5 percent. The risk-neutral probability is
$$q=\frac{100(1.05)-90}{120-90}=\frac{15}{30}=0.5.$$
A call with strike 100 has payoffs 20 and 0, so its risk-neutral price is
$$C_0=\frac{0.5(20)+0.5(0)}{1.05}=9.52\text{ dollars}.$$
A digital claim paying one dollar in the up state costs $0.5/1.05=0.4762$ dollars. As a consistency check, the risk-neutral expected stock price is
$$\mathbb{E}^{\mathbb{Q}}[S_1]=0.5(120)+0.5(90)=105.00\text{ dollars}=100(1.05),$$
so the discounted stock price is a martingale. At the boundary where the stock price is certain, $S_u=S_d$, the market is degenerate; when $S_d<S_0(1+r)<S_u$, the risk-neutral probability lies strictly between zero and one.

## Counterexample and common pitfalls

The claim that risk-neutral probabilities are the true probabilities of future stock moves is false. Suppose the physical up probability is 0.7 while the risk-neutral up probability is 0.5. The physical expected stock price is
$$\mathbb{E}^{\mathbb{P}}[S_1]=0.7(120)+0.3(90)=111.00\text{ dollars},$$
which corresponds to a 11 percent physical expected return rather than the 5 percent risk-free rate. Risk-neutral pricing replaces $\mathbb{P}$ by $\mathbb{Q}$ and discounts at the risk-free rate, so the two measures answer different questions and both are consistent with the same stock states.

### Common mistake

A common mistake is to discount a claim using the physical expected return of the underlying instead of the risk-free rate, or to treat the risk-neutral probability as a forecast that can be compared directly with historical frequencies. Another error is to assume that a risk-neutral measure is always unique: uniqueness requires market completeness, as stated by the second fundamental theorem. Finally, in a multi-period setting the risk-neutral probability must be applied period by period with the correct compounding convention, not once to the final payoff with an arbitrary exponent.

## Related concepts

This lesson builds on the one-step binomial replication and no-arbitrage arguments. It connects to the fundamental theorems of asset pricing, multi-step binomial trees, Girsanov's theorem for changing measures and the risk-neutral expectation representation of Black-Scholes prices.
