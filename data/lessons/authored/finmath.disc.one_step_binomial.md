# One-step binomial replication and no-arbitrage

A one-step binomial model reduces option pricing to linear algebra. With two future stock states and a risk-free bond, a derivative payoff can be replicated exactly by a portfolio of stock and borrowing. No-arbitrage equates the option price to the cost of that replicating portfolio, which also yields a risk-neutral expectation formula.

## One-step binomial replication and no-arbitrage: definition and assumptions

Let $S_0>0$ be the current stock price and let the stock move in one period to $S_u=S_0u$ or $S_d=S_0d$ with $u>d>0$. The annual risk-free rate is $r>-1$, so one dollar invested in the bond grows to $1+r$. No-arbitrage requires
$$d<1+r<u.$$
The risk-neutral probability of the up state is
$$q=\frac{1+r-d}{u-d}\in(0,1).$$
For a derivative with up payoff $C_u$ and down payoff $C_d$, the replicating portfolio holds $\Delta$ shares of stock and a bond position $B$ such that
$$\Delta S_0u+B(1+r)=C_u,\qquad \Delta S_0d+B(1+r)=C_d.$$
Solving gives
$$\Delta=\frac{C_u-C_d}{S_0(u-d)},\qquad B=\frac{C_u-\Delta S_0u}{1+r},$$
and the no-arbitrage option price is $C_0=\Delta S_0+B=[qC_u+(1-q)C_d]/(1+r)$. The model assumes a complete two-state market, frictionless trading, no dividends, constant rate and no default. If $1+r\le d$ or $1+r\ge u$, an arbitrage exists and the formula's probability leaves the interval $(0,1)$.

## One-step binomial replication and no-arbitrage: derivation and core formulas

Replication solves a two-by-two linear system. Subtract the down-state equation from the up-state equation to eliminate $B$: $\Delta S_0(u-d)=C_u-C_d$, which gives the delta formula. Substituting $\Delta$ into either equation gives $B$. Because the portfolio produces exactly the option payoff in both states, its cost today must equal the option price by no-arbitrage: if the option were cheaper, buy the option and short the replicating portfolio; if it were more expensive, do the reverse. The risk-neutral formula follows algebraically by rewriting
$$C_0=\frac{qC_u+(1-q)C_d}{1+r}$$
with $q$ defined as above, because the weights on $C_u$ and $C_d$ are positive and sum to one after discounting. Thus risk-neutral pricing and replication produce the same number, and the up-state probability is a pricing device rather than a physical forecast.

## One-step binomial replication and no-arbitrage: worked example and boundary cases

Take $S_0=100$, $u=1.2$, $d=0.9$, $r=5$ percent and a call with strike $K=100$. The risk-neutral probability is
$$q=\frac{1.05-0.9}{1.2-0.9}=0.5.$$
The payoffs are $C_u=\max(120-100,0)=20.00$ dollars and $C_d=\max(90-100,0)=0$ dollars, so
$$C_0=\frac{0.5(20)+0.5(0)}{1.05}=9.52\text{ dollars}.$$
The replicating portfolio has $\Delta=20/(100\times 0.3)=0.67$ shares and bond position
$$B=\frac{20-0.6667\times 120}{1.05}=-57.14\text{ dollars}.$$
Its cost is $\Delta S_0+B=66.67-57.14=9.52$ dollars, matching the risk-neutral price. At the boundary where $1+r=d$, the up probability $q=0$ and the stock replicates the bond in the down state; when $1+r=u$, $q=1$ and the up state carries all pricing weight.

## Counterexample and common pitfalls

If the no-arbitrage bounds are violated, the risk-neutral formula produces an invalid probability. Take $S_0=100$, $u=1.2$, $d=0.9$ and $r=25$ percent, so $1+r=1.25>u=1.2$. Then $q=(1.25-0.9)/(1.2-0.9)=1.1667$, which exceeds one. The violation corresponds to an arbitrage: short one share of stock for 100 dollars and invest the proceeds in the bond at 25 percent, which grows to 125 dollars. Buying the stock back at maturity costs 120 dollars in the up state or 90 dollars in the down state, so the strategy locks in a profit of at least 5 dollars in every state. Thus any claim that arbitrary parameters can be plugged into the binomial formula while ignoring $d<1+r<u$ is false.

### Common mistake

A common mistake is to use the physical up probability instead of the risk-neutral probability, or to discount the expected payoff at the stock's expected return rather than the risk-free rate. Another error is to forget to subtract $\Delta S_0u$ from $C_u$ in the bond position, or to check only the up state when constructing $\Delta$. Finally, the inequalities $d<1+r<u$ must be verified before using the formula; when they fail the market admits an arbitrage and the risk-neutral probability is not a probability.

## Related concepts

This lesson builds on option payoffs and discounting and introduces the replication argument behind binomial pricing. It leads to risk-neutral martingale pricing, multi-step binomial trees, American optimal stopping and the continuous-time limit that produces the Black-Scholes formula.
