# Market completeness and Second Fundamental Theorem

The second fundamental theorem of asset pricing characterizes market completeness through the uniqueness of risk-neutral probabilities. In a finite no-arbitrage market, every contingent claim can be replicated exactly if and only if the payoff matrix of traded assets has full column rank equal to the number of states, and in that case the state-price vector and risk-neutral measure are unique.

## Market completeness and the second fundamental theorem: definition and assumptions

Consider a finite no-arbitrage market with $m$ states and $n$ traded assets whose payoff matrix is $A\in\mathbb{R}^{m\times n}$, where column $i$ lists asset $i$ payoffs across the $m$ states. A contingent claim with payoff vector $y\in\mathbb{R}^m$ is replicable if there exists a portfolio vector $w\in\mathbb{R}^n$ such that $Aw=y$. The market is complete if every $y\in\mathbb{R}^m$ is replicable, which holds if and only if the columns of $A$ span $\mathbb{R}^m$, equivalently $\operatorname{rank}(A)=m$ and $n\ge m$. A state-price vector solves $A^\top\psi=p$, where $p$ is the vector of asset prices. Under no arbitrage at least one strictly positive $\psi$ exists; it is unique if and only if $A$ has full column rank $n$, and when the market is complete with $n=m$ linearly independent assets the solution $\psi=(A^\top)^{-1}p$ is unique. The second fundamental theorem states that a no-arbitrage market is complete if and only if the risk-neutral probability measure is unique. The framework assumes frictionless trading, finitely many states and assets and self-financing portfolios; redundant assets do not add spanning power, and rank-deficient markets leave claims unreplicable and multiple risk-neutral measures possible.

## Market completeness and the second fundamental theorem: derivation and core formulas

A market with $n$ assets and $m$ states can replicate a claim if $y$ lies in the column space of $A$. The column space has dimension $\operatorname{rank}(A)\le\min(m,n)$, so every claim in $\mathbb{R}^m$ can be replicated only when $\operatorname{rank}(A)=m$. For state prices, the equation $A^\top\psi=p$ is a linear system with $n$ equations and $m$ unknowns. If $n=m$ and $A$ is invertible, there is a unique solution $\psi$. If $n<m$ or the columns are linearly dependent, the matrix has a nullspace and either no solution or infinitely many solutions depending on $p$; in a no-arbitrage market with a positive solution, nonuniqueness means multiple risk-neutral measures exist and the price of a non-replicable claim is not uniquely determined by no-arbitrage. When the market is complete, any two risk-neutral measures must agree on every replicable claim and therefore on every state price, so the measure is unique. Conversely, if the market is incomplete there is a nonzero payoff vector orthogonal to all traded asset payoffs, which leaves room for different probability weights that price all traded assets.

## Market completeness and the second fundamental theorem: worked example and boundary cases

Take a two-state market with a stock trading at 100.00 dollars that pays 120.00 dollars in the up state and 90.00 dollars in the down state, together with a risk-free bond yielding 5 percent. The two assets have linearly independent payoffs, so the market is complete and the risk-neutral probability is unique. Solving $q(120)+(1-q)(90)=100(1.05)$ gives
$$q=\frac{105-90}{120-90}=50.00\text{ percent}.$$
Consider a claim paying 20 dollars in the up state and zero in the down state. Its replicating portfolio has delta
$$\Delta=\frac{20-0}{120-90}=0.6667$$
shares and bond position $B=(20-0.6667\times 120)/1.05=-57.1429$ dollars; the portfolio cost is $0.6667\times 100-57.1429=9.52$ dollars, which equals the discounted risk-neutral expectation $0.5(20)/1.05=9.52$. With one asset only, for example a bond paying 100 in both states, the payoff matrix has rank one in a two-state world, so a claim paying 100 in the up state and zero in the down state cannot be replicated; adding a redundant second bond with proportional payoffs still leaves rank one, so completeness requires linear independence rather than merely counting assets.

## Counterexample and common pitfalls

The claim that having more assets than states guarantees completeness is false if the payoffs are linearly dependent. In a two-state market, let asset 1 pay $(100,100)$ and asset 2 pay $(200,200)$. There are two assets but the payoff matrix has rank one, not two. A claim paying $(100,0)$ cannot be written as a combination of equal-state payoffs because every portfolio payoff has equal components in the two states. The market is incomplete and the state-price vector is not unique even though there is no arbitrage if prices are consistent. Both assets are valid, so the counterexample isolates rank deficiency rather than an invalid payoff.

### Common mistake

A common mistake is to assume that no arbitrage implies a unique option price. No arbitrage guarantees the existence of a risk-neutral measure, while uniqueness requires completeness and is equivalent to the spanning condition $\operatorname{rank}(A)=m$ in a finite model. Another error is to count redundant assets as extra spanning dimensions, or to solve $A^\top\psi=p$ without checking that the resulting state prices are strictly positive; a nonpositive solution is not a valid risk-neutral measure even if it satisfies the linear equations.

## Related concepts

This lesson builds on the first fundamental theorem, no-arbitrage pricing and linear systems and matrix rank. It leads to replicating portfolios in binomial trees, the uniqueness of risk-neutral probabilities in complete markets and the pricing of non-replicable claims by superhedging bounds in incomplete markets.
