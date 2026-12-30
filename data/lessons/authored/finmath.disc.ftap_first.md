# First Fundamental Theorem of Asset Pricing

The first fundamental theorem of asset pricing connects the absence of arbitrage with the existence of a positive pricing system. In a finite model, no arbitrage is equivalent to the existence of strictly positive state prices, which in turn define a risk-neutral probability measure and a discount factor for pricing every claim.

## First Fundamental Theorem of Asset Pricing: definition and assumptions

Consider a finite one-period model with states $s=1,\dots,m$ and asset payoffs $X_{i,s}$ and prices $p_i$. An arbitrage is a self-financing portfolio with zero initial cost, nonnegative payoff in every state and strictly positive payoff in at least one state; equivalently a portfolio with nonnegative cost and positive payoff or a zero-cost portfolio with nonnegative payoffs and one strict gain. A state-price vector $\psi=(\psi_1,\dots,\psi_m)$ is a vector with $\psi_s>0$ for every state such that every traded asset is priced by
$$p_i=\sum_{s=1}^{m}\psi_s X_{i,s}.$$
The first fundamental theorem of asset pricing states that in a finite frictionless model there is no arbitrage if and only if such a strictly positive state-price vector exists. The gross risk-free return is $1+r=1/\sum_s\psi_s$, and the risk-neutral probability of state $s$ is $q_s=\psi_s/\sum_j\psi_j$, so $p_i=(1/(1+r))\sum_s q_s X_{i,s}$. The model assumes finitely many states and assets, frictionless trading, no short-sale constraints and self-financing portfolios. Existence of a positive state-price vector is equivalent to no arbitrage; uniqueness of the vector is a separate completeness question.

## First Fundamental Theorem of Asset Pricing: derivation and core formulas

If a strictly positive state-price vector exists, then for any portfolio with payoffs $Y_s\ge 0$ and price $\sum_s\psi_s Y_s$, zero price with nonnegative payoffs forces every term $\psi_s Y_s=0$; since $\psi_s>0$ this implies $Y_s=0$ in every state, so no arbitrage can exist. Conversely, suppose no arbitrage exists. The set of attainable payoff-cost pairs is a linear subspace of $\mathbb{R}^{m+1}$ that does not intersect the positive orthant except at the origin. A separating hyperplane theorem produces a vector $(\psi,\lambda)$ strictly positive on that cone; normalizing and applying it to each asset gives prices equal to $\sum_s\psi_s X_{i,s}$ with $\psi_s>0$. Summing the state prices gives the price of a bond paying one in every state, so $1/(1+r)=\sum_s\psi_s$. Dividing each $\psi_s$ by this sum gives probabilities $q_s$ that sum to one and price every asset as a discounted expectation. State-price pricing is therefore linear in payoffs, and any mispriced derivative relative to its state-price value creates an arbitrage.

## First Fundamental Theorem of Asset Pricing: worked example and boundary cases

Suppose a one-period two-state model has strictly positive state prices $\psi_u=0.45$ and $\psi_d=0.45$. The price of a bond paying one dollar in each state is $0.45+0.45=0.90$, so the gross risk-free return is $1/0.90=1.1111$ and the annual risk-free rate is 11.11 percent. A security paying 100 dollars in the up state and 40 dollars in the down state has price
$$p=0.45(100)+0.45(40)=63.00\text{ dollars}.$$
Equivalently the risk-neutral probability is $q=0.45/0.90=0.5$ and the price is $0.90[0.5(100)+0.5(40)]=63.00$ dollars. At the boundary where state prices are tiny and positive, the implied risk-free rate is large and positive; when the state-price sum equals one, the implied risk-free rate is zero.

## Counterexample and common pitfalls

The claim that no arbitrage only requires state prices to sum to the bond price without requiring positivity is false. Suppose $\psi_u=0.6$ and $\psi_d=-0.1$. A claim paying one dollar only in the down state and zero in the up state would have price $-0.1$ under this pricing vector. An investor could receive 0.1 dollars today for buying that claim, pay nothing further, and receive at least zero in every state and one dollar in the down state, which is an arbitrage. Thus nonpositive state prices violate the theorem and the no-arbitrage hypothesis, even though the sum of the state prices might be arranged to match a bond price.

### Common mistake

A common mistake is to confuse the first fundamental theorem with the second: the first gives existence of a risk-neutral measure under no arbitrage, while uniqueness requires market completeness. Another error is to ignore the strict positivity requirement and allow zero or negative state prices, which admits arbitrage in some states. Finally, state prices must price all traded assets simultaneously; checking only one asset is insufficient to rule out arbitrage across the market.

## Related concepts

This lesson builds on no-arbitrage replication and risk-neutral probability. It leads to the second fundamental theorem on market completeness, to state-price deflators in discrete and continuous time, and to the pricing of derivatives by discounted risk-neutral expectations.
