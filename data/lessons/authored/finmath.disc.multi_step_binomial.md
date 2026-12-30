# Multi-step binomial trees and backward induction

A multi-step binomial tree extends one-step replication to many trading dates. At each node the option value is computed from the discounted risk-neutral expectation of its two children, starting from terminal payoffs at the leaves. Backward induction handles path dependence and early exercise, and the Cox-Ross-Rubinstein parameterization links the tree to continuous-time volatility.

## Multi-step binomial trees and backward induction: definition and assumptions

Let a binomial tree have $n\ge 1$ steps over horizon $T$, each of length $\Delta t=T/n$. At each step the stock price moves up by factor $u>1$ or down by factor $d<1$ with $u d=1$ under the recombining Cox-Ross-Rubinstein convention. A common choice is
$$u=e^{\sigma\sqrt{\Delta t}},\qquad d=\frac{1}{u}=e^{-\sigma\sqrt{\Delta t}},$$
with annual volatility $\sigma>0$. The one-step risk-neutral probability is
$$q=\frac{e^{r\Delta t}-d}{u-d}$$
for continuously compounded rate $r$, or $q=((1+r\Delta t)-d)/(u-d)$ under simple periodic compounding. At terminal node $j$ after $n$ steps the price is $S_0 u^j d^{n-j}$. For a European claim with terminal payoff $g(S)$, the price is the discounted risk-neutral expectation over all terminal nodes,
$$V_0=\frac{1}{(1+r)^n}\sum_{j=0}^{n}\binom{n}{j}q^j(1-q)^{n-j}g(S_0u^jd^{n-j}),$$
and equivalently the value at any node is $V=(qV_u+(1-q)V_d)/(1+r)$ by backward induction. The model assumes frictionless trading, complete markets, constant volatility and rate, no dividends and $0<q<1$. At $n=1$ it reduces to the one-step model; as $\Delta t\to 0$ with $\sigma$ fixed the price converges to the Black-Scholes price under suitable conditions.

## Multi-step binomial trees and backward induction: derivation and core formulas

Backward induction starts at step $n$ where the option value equals its payoff $g(S)$. For a node at step $n-1$, the option value is the present value of the expected payoff under the risk-neutral probability $q$: $V=(qV_u+(1-q)V_d)/(1+r\Delta t)$. Repeating this recursion from the leaves back to the root computes the time-zero price without enumerating all $2^n$ paths separately because the tree recombines: an up-then-down path and a down-then-up path end at the same price $S_0ud$. The discount factor per step is $1/(1+r\Delta t)$, and applying it $n$ times produces $(1+r\Delta t)^{-n}$. The binomial sum arises because the number of up moves $j$ follows a binomial distribution with parameter $n$ and $q$, and each node with $j$ up moves has multiplicity $\binom{n}{j}$. The CRR factors are chosen so that the log return per step has mean and variance matching geometric Brownian motion to first order: $\ln u$ and $\ln d$ are symmetric around zero with magnitude $\sigma\sqrt{\Delta t}$.

## Multi-step binomial trees and backward induction: worked example and boundary cases

Take $S_0=100$, $u=1.2$, $d=0.9$, $r=5$ percent, $K=100$ and two steps with per-step discount 1.05. The risk-neutral probability remains $q=(1.05-0.9)/(1.2-0.9)=0.5$. Terminal stock prices are $S_0u^2=144$, $S_0ud=108$ and $S_0d^2=81$, giving call payoffs 44.00, 8.00 and 0 dollars. Backward induction at the up node gives 24.76 dollars and at the down node gives 3.81 dollars, so the root value is
$$C_0=\frac{0.524.76+0.53.81}{1.05}=13.61\text{ dollars}.$$
The direct binomial formula gives the same result: $(0.25\times 44+0.5\times 8+0.25\times 0)/1.05^2=13.61$. At the boundary $n=1$ the sum collapses to the one-step formula, and when the option is far out of the money all terminal payoffs are zero and the tree returns zero.

## Counterexample and common pitfalls

Choosing parameters that violate the no-arbitrage bounds breaks the interpretation of $q$ as a probability. For $u=1.2$, $d=0.9$ and $r=25$ percent per step, $1+r=1.25>u$, so $q=(1.25-0.9)/(1.2-0.9)=1.1667>1$. The tree would assign a negative probability weight $1-q$ to the down state and produce nonsense prices. The parameters satisfy $0<d<u$ and positive rate but fail $d<1+r<u$; an investor can invest in the bond funded by shorting the stock for a guaranteed profit because the bond outgrows the stock even in its best state.

### Common mistake

A common mistake is to discount every terminal payoff by $(1+r)^n$ without multiplying by the binomial probability weights, or to use the same probability for up and down moves when $q$ is not 0.5. Another error is to forget that the CRR tree recombines, which drastically reduces computation and produces the binomial sum, or to change volatility across steps without recalibrating $u$ and $d$ and $q$ consistently. For American options, backward induction must also compare continuation value with immediate exercise at every node, not only at the root.

## Related concepts

This lesson builds on the one-step binomial model and risk-neutral probability. It leads to American option optimal stopping, barrier and lookback tree methods, convergence to the Black-Scholes formula and numerical option pricing in practice.
