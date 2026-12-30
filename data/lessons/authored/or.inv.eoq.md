# Economic order quantity and square-root law

The economic order quantity balances two competing inventory costs: every order incurs a fixed setup or ordering cost, while carrying inventory incurs a holding cost proportional to the amount stored. Ordering infrequently saves setup cost but raises average inventory, while ordering frequently does the reverse. Minimizing the sum produces the square-root law, in which the optimal lot size grows with the square root of demand.

## Definition and notation

Consider a single product with deterministic annual demand $D > 0$ units per year, fixed ordering cost $K > 0$ per order and holding cost $h > 0$ per unit per year. Let $Q > 0$ be the order quantity in units. Under the economic order quantity model, orders arrive instantaneously when inventory reaches zero, so the inventory level cycles linearly between $Q$ and 0. Average inventory is $Q/2$ and the number of orders per year is $D/Q$.

Total annual variable cost, excluding purchase cost, is
$$TC(Q) = K \frac{D}{Q} + h \frac{Q}{2}.$$
The economic order quantity is
$$Q^* = \sqrt{\frac{2DK}{h}},$$
the minimum annual ordering plus holding cost is $\sqrt{2DKh}$ and the optimal number of orders per year is $D/Q^* = \sqrt{Dh/(2K)}$.

## Assumptions and derivation

The model assumes deterministic constant demand, instantaneous replenishment with zero lead time or known constant lead time, no quantity discounts, no shortages or backorders, constant unit purchase price and a holding cost linear in quantity. If demand is stochastic, if orders have capacity limits or if holding cost is a percentage of item value, the formula must be adapted or replaced by a stochastic policy.

Differentiate $TC(Q)$ with respect to $Q$:
$$TC'(Q) = -\frac{KD}{Q^2} + \frac{h}{2}.$$
Setting the derivative to zero gives $h Q^2 = 2KD$, hence $Q^* = \sqrt{2DK/h}$. The second derivative $TC''(Q) = 2KD/Q^3$ is positive for every $Q > 0$, so this stationary point is a strict global minimum on the positive domain.

Substituting $Q^*$ into the two cost terms shows that at the optimum ordering cost equals holding cost:
$$K\frac{D}{Q^*} = \sqrt{\frac{DKh}{2}} = h\frac{Q^*}{2}.$$
Their sum is therefore twice either term, giving $\sqrt{2DKh}$. The square-root law follows because $Q^*$ scales as $D^{1/2}$, so quadrupling demand doubles the optimal order size rather than quadrupling it.

## Algorithm and worked example

To apply the model, collect annual demand $D$, ordering cost $K$ and annual unit holding cost $h$, verify they use compatible time units, compute $Q^* = \sqrt{2DK/h}$, then evaluate $TC(Q^*)$ and order frequency if needed. Check that demand and cost parameters are positive and that holding cost is expressed per unit per year, not as a fraction of price unless converted.

Worked example. A distributor has annual demand $D = 1000$ units, ordering cost $K = 20$ per order and holding cost $h = 2$ per unit per year. The economic order quantity is
$$Q^* = \sqrt{\frac{2 \times 1000 \times 20}{2}} = \sqrt{20000} \approx 141.42 \text{ units}.$$
The minimum annual ordering plus holding cost is
$$\sqrt{2 \times 1000 \times 20 \times 2} = \sqrt{80000} \approx 282.84.$$
At $Q^*$, ordering cost and holding cost each equal about 141.42. The optimal order frequency is
$$\frac{D}{Q^*} = \frac{1000}{141.42} \approx 7.07 \text{ orders per year}.$$

## Counterexample

The EOQ formula assumes the cost function is smooth and convex with constant per-order cost. Suppose a supplier offers a large quantity discount with a price break at $Q = 500$ and the discount reduces unit price enough to matter. The all-units purchase cost is no longer constant, so minimizing $KD/Q + hQ/2$ alone compares costs at the wrong price. The true optimum may lie at the breakpoint 500 even though $Q^*$ is far smaller.

A second failure occurs with lumpy or finite-horizon demand. If a firm needs exactly one machine this year and none next year, ordering the square-root quantity creates leftover inventory with no future demand. EOQ assumes a stationary infinite-horizon demand stream, so finite-horizon lot sizing requires dynamic programming instead.

## Common mistakes

Students frequently mix units, using daily demand with an annual holding cost or expressing $h$ as a percentage of price without multiplying by the unit price. Another mistake forgets the square root and minimizes only ordering cost or only holding cost, which pushes $Q$ to an extreme boundary.

A common algebraic error reports $(2DK/h)$ instead of its square root as the order quantity. Finally, treating $Q^*$ as the reorder point confuses order size with timing; lead time determines when to order, while EOQ determines how much to order.

## Related concepts

EOQ is a one-variable calculus optimization problem built on derivative and second-derivative tests. It extends to the economic production quantity with finite production rates and quantity discounts and it supplies the order-quantity logic inside continuous-review $(Q,R)$ policies and multi-echelon models.
