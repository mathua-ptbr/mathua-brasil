# Dynamic lot sizing and the Wagner-Whitin property

Dynamic lot sizing plans production or orders over a finite horizon with time-varying known demand. Each period with an order incurs a fixed setup cost and units produced early to satisfy later demand incur holding cost. The Wagner-Whitin dynamic program finds the minimum-cost schedule by exploiting the zero-inventory-ordering property, which says that an optimal plan never carries inventory into a period where a new order is placed.

## Definition and notation

Let periods $t = 1, \dots, T$ have known demands $d_t \ge 0$. Setup cost is $K$ per period with positive production, holding cost is $h$ per unit per period and no backlogging is allowed. Let $x_t$ be production in period $t$ and $I_t$ ending inventory, with $I_0 = I_T = 0$ and balance $I_t = I_{t-1} + x_t - d_t$. Period $t$ incurs setup cost $K$ if $x_t > 0$ and holding cost $h I_t$.

The Wagner-Whitin recurrence computes the minimum cost $C(t)$ to satisfy demands in periods $1,\dots,t$:
$$C(0) = 0, \qquad C(t) = \min_{1 \le j \le t} \left\{ C(j-1) + K + h \sum_{i=j+1}^{t} (i-j) d_i \right\}.$$
Here $j$ is the most recent order period covering demand through $t$ and the sum charges holding cost for each unit of demand $d_i$ held from period $j$ to period $i$.

## Assumptions and derivation

The model assumes deterministic known demands, constant setup and holding costs across periods, no capacity limits, no backlogging and linear holding cost proportional to units and time held. Demand and costs are nonnegative.

The zero-inventory-ordering property follows from an exchange argument. Suppose an order occurs in period $t$ while ending inventory $I_{t-1} > 0$ from an earlier order. Those units were produced earlier and carried into period $t$, so their production can be shifted later to period $t$ without increasing setup cost if period $t$ already has an order and it strictly reduces or preserves holding cost. Shifting continues until incoming inventory at an order period is zero. Thus there exists an optimal plan that orders only when inventory reaches zero.

With zero-inventory ordering, each order covers a consecutive block of demand until the next order. If the block starts at period $j$ and ends at period $t$, setup cost is $K$ and demand in period $i$ is held for $i-j$ periods at cost $h(i-j)d_i$. Taking the minimum over possible block starts $j$ gives the recurrence. Because the residual problem for periods $j,\dots,t$ is independent of earlier periods once period $j-1$ ends with zero inventory, optimal substructure holds and the dynamic program returns the global optimum.

## Algorithm and worked example

Compute $C(0)=0$, then for $t = 1, \dots, T$ evaluate every candidate last order period $j \in \{1,\dots,t\}$, compute the block cost $K + h\sum_{i=j+1}^{t}(i-j)d_i$, add $C(j-1)$ and store the minimum along with the minimizing $j$ for backtracking. Complexity is $O(T^2)$ time and $O(T)$ memory. Backtracking from $T$ recovers order periods.

Worked example. Consider three periods with demands $d_1 = 10$, $d_2 = 8$, $d_3 = 6$, setup cost $K = 100$ and holding cost $h = 2$ per unit per period. The four possible zero-inventory order schedules including period 1 are:

- Order every period: $3 \times 100 = 300$.
- Order periods 1 and 2, with period 2 covering $d_2$ and $d_3$: setup 200 plus holding $2 \times 6 = 12$, total 212.
- Order periods 1 and 3, with period 1 covering $d_1$ and $d_2$: setup 200 plus holding $2 \times 8 = 16$, total 216.
- Order only period 1, covering all demand: setup 100 plus holding $2 \times 8 + 2 \times 2 \times 6 = 16 + 24 = 40$, total 140.

The minimum is 140, so the optimal plan produces all demand in period 1.

A single order covering periods 1 and 2 with setup $K$ and holding $h$ costs $K + h d_2$. For $K = 100$, $h = 2$ and $d_2 = 8$, that plan costs $100 + 16 = 116$.

## Counterexample

A lot-for-lot policy that orders exactly each period's demand is feasible and avoids holding cost, but it is not generally optimal when setup costs are large. In the worked example lot-for-lot costs 300 while ordering everything in period 1 costs 140. Conversely, always ordering everything in period 1 is not always optimal either when holding cost is large relative to setup cost or when early demand is small; the dynamic program is needed to compare blocks.

A schedule that orders in period $t$ while carrying positive inventory violates the zero-inventory-ordering property. It can still be feasible, but an exchange can shift the earlier excess production to period $t$ and reduce holding cost without extra setup, so such a schedule is dominated.

## Common mistakes

Students often evaluate holding cost as $h$ times total block demand once rather than weighting each period's demand by the number of periods it is held. Demand used in period $i$ is held $i-j$ periods, so the multiplier $(i-j)$ belongs inside the sum.

Another mistake treats the Wagner-Whitin property as an assumption that every optimal plan has no inventory in any period. The property says inventory is zero at an order period, not that inventory is always zero. Students also forget the $C(j-1)$ residual cost and compare only the last block, missing interactions with earlier setup decisions.

## Related concepts

Wagner-Whitin dynamic lot sizing builds on dynamic programming and EOQ cost logic. The zero-inventory-ordering property connects to $(s,S)$ policies under stochastic demand, while capacity-constrained or backlogging lot-sizing extensions require richer state variables.
