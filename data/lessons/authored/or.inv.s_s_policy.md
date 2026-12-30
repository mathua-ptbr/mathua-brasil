# Fixed ordering costs and (s, S) inventory policies

When placing an order costs a fixed amount regardless of order size, ordering up to a target on every review becomes wasteful. An $(s,S)$ policy instead waits until inventory position drops to or below a reorder point $s$, then places a single order that raises inventory position to an order-up-to level $S$. The gap $S-s$ gives the policy a target lot size that amortizes fixed ordering cost while $s$ protects against demand during lead time.

## Definition and notation

Let $x$ denote the current inventory position, equal to on-hand inventory plus on-order pipeline minus backorders. An $(s,S)$ policy has parameters $s < S$ with order decision
$$q = \begin{cases} S - x, & x < s, \\ 0, & x \ge s. \end{cases}$$
The reorder point is often written $s = dL + ss$, where $d$ is demand per period, $L$ is lead time and $ss$ is safety stock. The average order quantity is approximately $S - s$ in a stationary renewal cycle and annual ordering cost for order size $Q$ is $KD/Q$ with fixed order cost $K$ and annual demand $D$.

## Assumptions and derivation

The stationary $(s,S)$ policy assumes demand is stationary or well approximated by a stationary distribution, lead time is fixed, holding and shortage costs are known, fixed order cost $K > 0$ and there is no capacity limit on a single order. It assumes orders can be placed only at review epochs (periodic review) or continuously and that inventory position is observable. With fixed ordering cost, the optimal policy has at most one order-up-to level and one trigger under standard convex cost assumptions.

The reorder point formula decomposes lead-time demand into its mean $dL$ plus buffer $ss$. If $ss = 0$, inventory position reaches $s$ exactly when expected demand during lead time would exhaust on-hand stock, so any demand fluctuation causes shortage risk. Adding $ss$ raises the trigger so that expected lead-time demand is covered with safety margin.

For fixed order cost $K$ and annual demand $D$, total annual ordering cost at constant order quantity $Q$ is $K D / Q$. Ordering in larger lots lowers the number of orders and the total ordering cost, which is why the gap $S-s$ should be larger when $K$ is large. The $(s,S)$ form balances this fixed charge against holding the resulting lot and shortage risk near the trigger.

## Algorithm and worked example

To operate the policy, at each review compute inventory position $x$. If $x \ge s$, do nothing. If $x < s$, order $S - x$ units. To choose parameters, estimate lead-time demand and safety stock to set $s$, then choose a lot size $Q = S - s$ using EOQ logic or a dynamic programming search over the demand distribution. Increasing $K$ raises the desired $Q$ and widens $S-s$, while higher holding cost narrows the gap.

Worked example. An inventory system uses $s = 80$ and $S = 200$. A demand review finds inventory position $x = 55$. Because $55 < 80$, the policy orders
$$q = S - x = 200 - 55 = 145 \text{ units}.$$
If inventory position were $x = 95$, the policy would order 0 units because $95 \ge 80$.

For a reorder point calculation, suppose demand is $d = 20$ units per period, lead time is $L = 3$ periods and safety stock is $ss = 15$ units. Then
$$s = dL + ss = 20 \times 3 + 15 = 75 \text{ units}.$$

For annual ordering cost, if fixed order cost is $K = 120$, annual demand is $D = 2400$ and order size is $Q = 300$, then ordering cost is
$$K\frac{D}{Q} = 120 \times \frac{2400}{300} = 120 \times 8 = 960 \text{ per year}.$$

## Counterexample

An $(s,S)$ policy with $s = S$ has zero order-up-to gap. When inventory position falls below the single threshold, the policy orders only enough to return to the same threshold, which behaves like a base-stock policy and cannot amortize fixed ordering cost. Conversely, an $S$ far above $s$ reduces order frequency but may hold excessive cycle stock.

A common failure is applying a stationary $(s,S)$ policy directly to seasonal or strongly trending demand. If demand doubles next season, a fixed $s$ based on average demand becomes too low during peak periods and too high during slow periods. Dynamic lot sizing or forecast-updated policies are required when demand is nonstationary.

## Common mistakes

Students often confuse the reorder point $s$ with safety stock $ss$. Safety stock is only the buffer portion $s - dL$; the reorder point itself includes expected lead-time demand. Another mistake uses $S-s$ as the reorder point instead of the approximate order size.

In the order decision, a common error orders when $x = s$ instead of when $x < s$ or orders $S$ units rather than $S - x$. Finally, ignoring lead time in $s$ triggers orders too late and causes stockouts even though on-hand inventory may look adequate.

## Related concepts

The $(s,S)$ policy combines the base-stock order-up-to idea with a fixed ordering cost and therefore links to EOQ lot sizing. Dynamic Wagner-Whitin lot sizing handles deterministic time-varying demand with setup costs, while continuous-review $(Q,R)$ policies combine a fixed reorder point with a fixed order quantity.
