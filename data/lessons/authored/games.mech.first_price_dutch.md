# First-price sealed-bid and Dutch auctions

In a first-price sealed-bid auction the highest bidder wins and pays its own bid, so bidders must shade below their values to earn surplus. The Dutch auction is strategically equivalent to the first-price sealed-bid format because the first bidder to accept the declining price commits to pay exactly that price. Under symmetric independent private values with uniform distributions, equilibrium bids have a simple closed form.

## Bid shading with uniform values

With $n$ risk-neutral bidders whose values are independent and uniform on an interval $[0,M]$, the symmetric equilibrium bid for a bidder with value $v$ is
$$b(v)=\frac{n-1}{n}v.$$
For example with $n=4$ bidders, value $v=800$ and $M=1000$, the equilibrium bid is $(3/4)(800)=600$. The bid increases with value and with the number of bidders; as competition increases the bid approaches the true value. With fewer bidders, each shades more aggressively to retain surplus.

## Winner surplus in a first-price auction

In a first-price auction the winner pays its own bid $b$ and values the object at $v$, so surplus is
$$v-b.$$
For example a bidder with value 250 who bids 190 wins and earns 60; if it had bid 250 and won, surplus would be zero. Bidding lower increases surplus conditional on winning but reduces the probability of winning. The equilibrium bid balances these two effects so that expected payoff is maximized at the symmetric equilibrium.

## Dutch auction price path

A Dutch auction starts at a high announced price $P$ and lowers the price continuously or in discrete steps. If the price falls by $d$ per second, then after $t$ seconds the clock price is
$$P-dt.$$
For example a clock starting at 500 and falling by 15 per second shows $500-15(8)=380$ after 8 seconds. A bidder decides how long to wait before claiming the object; the stopping price is the actual payment. Strategically the decision of when to stop is equivalent to choosing a bid in a sealed-bid first-price auction.

## Definition

A first-price sealed-bid auction has $n$ bidders submitting bids simultaneously; the highest bidder wins and pays its own bid. A Dutch auction starts at a price $P$ and decreases over time until some bidder elects to buy at the current price. In the symmetric independent private values model, values $V_i$ are i.i.d. draws from a continuous distribution $F$ on $[0,M]$ with density $f$, and a symmetric equilibrium bidding function $b(v)$ satisfies the first-order condition for maximizing $(v-b)\Pr(\text{win}\mid b)$.

## Derivation

Suppose all rivals use the same increasing bidding function $b$. If a bidder with value $v$ bids $b$, it wins when all rivals have values below $b^{-1}(b)$, which occurs with probability $F(b^{-1}(b))^{n-1}$. Expected payoff is $(v-b)F(b^{-1}(b))^{n-1}$. At a symmetric equilibrium $b=b(v)$ so $b^{-1}(b(v))=v$. Taking the derivative with respect to the bid and setting it to zero yields the differential equation $b'(v)F(v)^{n-1}=(v-b(v))(n-1)f(v)F(v)^{n-2}$. With uniform $F(v)=v/M$ and $f=1/M$, the solution with boundary condition $b(0)=0$ is $b(v)=(n-1)v/n$. The Dutch auction yields the same stopping rule because waiting to accept at price $b$ is equivalent to committing to bid $b$ in the sealed-bid format.

## Worked example

Five bidders have independent values uniform on $[0,1000]$ and one bidder has value 700. The symmetric equilibrium bid is $(5-1)/5\cdot700=560$. If the bidder wins at 560, its surplus is $700-560=140$. In a Dutch auction clock starting at 1000 and falling by 20 per second, the bidder plans to accept when the clock reaches 560, which occurs after $(1000-560)/20=22$ seconds. If the clock reaches 620 after 19 seconds, the bidder waits rather than accepting because $620>560$.

## Counterexample

The linear bid-shading formula does not apply to arbitrary value distributions or risk attitudes. With a value distribution skewed toward high valuations, the equilibrium bid is not a constant fraction of value, and with risk-averse bidders equilibrium bids can be higher than risk-neutral bids because winning is valued more strongly. Also with asymmetric bidders there is no single symmetric bidding function and the Dutch auction is strategically equivalent to first-price sealed-bid only under the same information and commitment assumptions.

### Common mistake

Students sometimes use the second-price payment rule in a first-price auction or subtract the bid from the second-highest value. In a first-price auction the winner pays its own bid, so equilibrium bids must be computed by accounting for the probability of winning rather than bidding truthfully.

## Related concepts

This lesson builds on Second-price Vickrey and ascending English auctions. It provides the foundation for Revenue equivalence theorem.
