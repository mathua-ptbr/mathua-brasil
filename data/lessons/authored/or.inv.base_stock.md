# Periodic-review base-stock policies

A periodic-review base-stock policy reviews inventory at regular intervals and raises the inventory position to a fixed order-up-to level whenever it falls below that level. The policy is optimal for a single-stage stochastic periodic-review problem without fixed ordering costs because every period's decision is a fresh newsvendor problem. Inventory position, not on-hand inventory alone, drives the order decision because units already in the pipeline will arrive before future reviews.

## Definition and notation

Let inventory position be
$$IP = \text{on-hand inventory} + \text{on-order pipeline} - \text{backorders}.$$
A base-stock policy has a fixed base-stock level $S$ and places an order
$$q = \max(0, S - IP)$$
at each review. In a deterministic setting with demand $d$ per period, lead time $L$ periods and review interval $R$ periods, the risk period spans $L + R$ periods and the base-stock level is $S = d(L+R)$. In a stochastic setting with per-period demand mean $d$, standard deviation $\sigma$, lead time $L$ and safety factor $z$, the level is $S = dL + z\sigma\sqrt{L}$.

## Assumptions and derivation

The policy assumes periodic review with a fixed interval, known demand distribution or deterministic demand, no fixed ordering cost, no capacity constraint on order size and independent identically distributed demand across periods when the square-root safety stock is used. Lead time is deterministic or the demand over lead time is summarized by mean $dL$ and standard deviation $\sigma\sqrt{L}$. Orders arrive after lead time and inventory position includes all outstanding orders.

With no fixed cost, ordering up to $S$ each period is optimal because the only tradeoff is between shortage and holding cost. When lead-time demand is normally distributed with mean $\mu_L = dL$ and standard deviation $\sigma_L = \sigma\sqrt{L}$, the cycle service level for base-stock $S$ is
$$\Pr(D_L \le S) = \Phi\left(\frac{S - \mu_L}{\sigma_L}\right).$$
Choosing $S = \mu_L + z\sigma_L$ sets the service level to $\Phi(z)$. The safety stock is the buffer $z\sigma_L$ above expected lead-time demand.

For deterministic demand, demand during the time until the next order after the current one arrives is $d(L+R)$ because a review takes $R$ periods and delivery takes $L$ periods. The order-up-to level must cover both lead time and review interval to avoid a stockout before the next opportunity to order. The order quantity then simply closes the gap $S - IP$.

## Algorithm and worked example

At each review, observe on-hand inventory, pipeline orders and backorders, compute inventory position $IP$, compare it with $S$ and order $\max(0,S-IP)$. To set $S$ in the stochastic case, estimate lead-time demand mean $dL$ and standard deviation $\sigma\sqrt{L}$, choose a safety factor $z$ from the target service level and add safety stock to the mean. In the deterministic case, multiply demand rate by lead time plus review interval.

Worked example. A periodic-review system has deterministic demand $d = 40$ units per period, lead time $L = 3$ periods, per-period demand standard deviation $\sigma = 8$ and safety factor $z = 2$. Its base-stock level is
$$S = 40 \times 3 + 2 \times 8 \times \sqrt{3} \approx 120 + 27.71 = 147.71 \text{ units}.$$

For an order decision, suppose the base-stock level is $S = 200$. On-hand inventory is 85 units and 60 units are already on order in the pipeline, with no backorders. Inventory position is $85 + 60 = 145$, so the order quantity is
$$q = \max(0, 200 - 145) = 55 \text{ units}.$$

For a deterministic policy with $d = 30$, $L = 2$ and $R = 1$, the risk period is $L + R = 3$ periods, so $S = 30 \times 3 = 90$ units.

## Counterexample

A base-stock policy can be a poor fit when fixed ordering costs are significant. If placing an order costs $K = 500$ regardless of quantity, ordering a small amount $q = S - IP$ every time inventory dips below $S$ incurs repeated setup costs. The optimal policy with fixed cost is an $(s,S)$ policy that waits until inventory position falls to a lower trigger $s$ and then orders a larger lot up to $S$. Ignoring $K$ and using base-stock can multiply ordering cost and increase total cost.

A second counterexample is treating inventory position as on-hand inventory only. If on-hand inventory is 20, pipeline is 100 and $S = 150$, using only on-hand would order 130 units, bringing true inventory position to 250 and creating avoidable excess inventory when the pipeline arrives.

## Common mistakes

A common mistake omits the review period $R$ from the deterministic risk period and sets $S = dL$, causing a stockout during the interval between reviews. Another mistake includes pipeline orders twice or omits backorders when computing inventory position.

In stochastic formulas, students use $\sigma$ instead of $\sigma\sqrt{L}$ for lead-time demand standard deviation, which ignores variance accumulation across $L$ periods. A related error treats the safety factor $z$ as a probability instead of the standard normal quantile corresponding to the target cycle service level.

## Related concepts

Periodic-review base-stock policies connect directly to the newsvendor critical fractile and to continuous-review $(Q,R)$ policies. They are the building block for multi-echelon serial supply chains and for bullwhip models, where forecast updating and lead time amplify orders.
