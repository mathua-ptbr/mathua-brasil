# Revenue equivalence theorem

The revenue equivalence theorem says that in a symmetric independent private values setting, any two auction mechanisms that allocate efficiently and give the lowest type zero expected utility yield the same expected revenue. First-price and second-price auctions therefore generate the same seller revenue even though payment rules differ. The theorem links allocation rules to expected payments through each bidder's information rent.

## Expected revenue with uniform values

For $n$ bidders with independent values uniform on $[0,V]$ and efficient allocation, expected revenue is
$$E[R]=\frac{n-1}{n+1}V.$$
For example with $n=4$ bidders and $V=1000$, expected revenue is $(3/5)(1000)=600$. Both a first-price auction and a second-price auction generate this expected revenue under symmetric equilibrium behavior. As $n$ grows the fraction $(n-1)/(n+1)$ approaches one, so competition drives revenue toward the maximum value.

## Bidder expected utility and payments

In any efficient symmetric auction with participation value zero at the lowest type, a bidder with value $v$ who wins with probability $\Pi(v)$ and has expected payment $M(v)$ receives expected utility
$$u(v)=\Pi(v)v-M(v).$$
For example if a bidder wins with probability 60 percent, has value 200 and expected payment 80, expected utility is $0.6(200)-80=40$. Revenue equivalence pins down $M(v)$ once the allocation rule $\Pi(v)$ is fixed, so different payment schemes that implement the same allocation yield the same expected payments.

## Reserve prices and seller revenue

A reserve price $r$ means the seller will not sell below $r$. In a second-price auction with reserve $r$, highest bid $h$ and second-highest bid $s$, a sale occurs only if $h\ge r$, and the price paid is
$$p=\max(r,s).$$
For example with reserve 150, highest bid 300 and second-highest bid 120, the winner pays 150 rather than 120. If the second-highest bid exceeded the reserve, say 180, the price would be 180. A reserve can raise revenue when the second-highest value is low but risks no sale when all bids fall below it.

## Definition

Consider a symmetric independent private values auction with $n$ bidders, values drawn i.i.d. from a distribution $F$ with positive density on an interval, and risk-neutral bidders and seller. An allocation rule assigns the object to a bidder with the highest value (efficient allocation). A direct mechanism is incentive compatible and individually rational if each type reports truthfully and receives nonnegative expected utility. The revenue equivalence theorem states that any two such mechanisms with the same allocation rule and the same expected utility for the lowest type yield the same expected payment for every type and hence the same expected seller revenue.

## Derivation

Let $U(v)$ be the equilibrium expected utility of a bidder with value $v$ and let $Q(v)$ be the probability of winning. Incentive compatibility implies the envelope condition $U'(v)=Q(v)$ almost everywhere, because a small increase in value does not change the optimal report to first order. Integrating from the lowest type $v_0$ gives $U(v)=U(v_0)+\int_{v_0}^v Q(t)\,dt$. Since expected utility equals $vQ(v)-M(v)$ for payment $M(v)$, expected payment is $M(v)=vQ(v)-U(v)$. Thus the payment schedule is determined entirely by the allocation rule and the boundary utility $U(v_0)$. For uniform values on $[0,V]$ with efficient allocation, the highest value has distribution with expectation $V(n-1)/(n+1)$, and the expected payment of the winner equals that expected order statistic, giving seller revenue $V(n-1)/(n+1)$.

## Worked example

Suppose $n=3$ bidders have independent values uniform on $[0,1]$ and the seller uses an efficient auction with no reserve. Revenue equivalence predicts expected revenue
$$\frac{3-1}{3+1}\cdot1=\frac12.$$
In a second-price auction the seller receives the second-highest of three uniform draws, whose expectation is $1/2$. In a symmetric first-price auction each bidder uses the bidding function $b(v)=2v/3$, and the same expected payment $1/2$ results. If the seller sets a reserve of 0.4, the price paid is the maximum of the reserve and the second-highest bid, which changes the revenue calculation because the allocation is no longer the same in all states.

## Counterexample

Revenue equivalence fails when the allocation rule differs or when the lowest type receives a different expected utility. Suppose the seller sets a reserve price that sometimes leaves the object unsold even when bidders have positive values. The allocation rule is no longer efficient in all states, so expected revenue can change and is not pinned by the no-reserve formula. Similarly if bidders are risk-averse or values are correlated, the symmetry and private-values hypotheses fail and different auction formats can yield different revenues.

### Common mistake

Students sometimes think revenue equivalence says first-price and second-price auctions have identical bid functions or identical payments in every realization. It says expected revenue and expected payments given the allocation are equal, while actual payments differ: first-price winners pay their own bids and second-price winners pay the second-highest bid.

## Related concepts

This lesson builds on First-price sealed-bid and Dutch auctions. It provides the foundation for Virtual valuations and Myerson optimal auctions.
