# Continuous-review (Q, R) policies and safety stock

A continuous-review $(Q,R)$ policy monitors inventory position after every demand transaction. When inventory position drops to the reorder point $R$, the system places an order for a fixed quantity $Q$. The reorder point must cover expected demand during the lead time plus safety stock that buffers random demand fluctuations, while $Q$ controls cycle stock and order frequency.

## Definition and notation

Under a continuous-review $(Q,R)$ policy, an order of fixed size $Q$ is triggered whenever inventory position reaches or falls below reorder point $R$. Let mean demand be $d$ per period, per-period demand standard deviation be $\sigma$, lead time be $L$ periods and safety factor be $z \ge 0$. Safety stock is
$$SS = z \sigma \sqrt{L},$$
the reorder point is
$$R = dL + z\sigma\sqrt{L},$$
and average inventory, including cycle stock and safety stock, is
$$I_{\text{avg}} = \frac{Q}{2} + z\sigma\sqrt{L}.$$
The safety factor $z$ corresponds to a cycle service level $\Pr(D_L \le R) = \Phi(z)$ when lead-time demand $D_L$ is approximately normal.

## Assumptions and derivation

The model assumes continuous monitoring of inventory position, deterministic lead time, independent identically distributed demand across periods with finite standard deviation, no capacity constraint on order size and no quantity discounts in the basic version. Lead-time demand has mean $dL$ and variance $\sigma^2 L$ because variances of $L$ independent periods add. Its standard deviation is therefore $\sigma\sqrt{L}$. If demand is normally distributed per period, the sum of $L$ periods is normal with those parameters.

Setting $R = dL + z\sigma\sqrt{L}$ makes the standardized lead-time demand threshold $z = (R - dL)/(\sigma\sqrt{L})$. The probability that demand during lead time does not exceed $R$ equals $\Phi(z)$, so choosing $z$ implements a target cycle service level. Safety stock $SS = R - dL = z\sigma\sqrt{L}$ is the buffer above expected lead-time demand.

Average inventory equals $Q/2$ cycle stock plus safety stock because inventory position cycles between $R$ and $R+Q$, with on-hand stock declining at rate $d$ and replenishment restoring it. Safety stock is held as a floor that is consumed only when lead-time demand exceeds its mean. The order quantity $Q$ can be approximated by EOQ when demand and costs are deterministic enough, but $Q$ and $R$ play different roles: $Q$ balances ordering and holding cost, while $R$ determines service level.

## Algorithm and worked example

At every demand event, update on-hand inventory and pipeline, compute inventory position and check whether it is at or below $R$. If so, order $Q$ units. To set parameters, estimate $d$, $\sigma$ and $L$, choose $z$ from the target service level, compute safety stock $z\sigma\sqrt{L}$ and reorder point $dL + z\sigma\sqrt{L}$ and separately choose $Q$ from cost balancing or a prescribed lot size.

Worked example. A continuous-review system has safety factor $z = 2$, per-period demand standard deviation $\sigma = 9$ and lead time $L = 4$ periods. Safety stock is
$$SS = 2 \times 9 \times \sqrt{4} = 2 \times 9 \times 2 = 36 \text{ units}.$$
If mean demand is $d = 50$ units per period, the reorder point is
$$R = 50 \times 4 + 36 = 200 + 36 = 236 \text{ units}.$$
If the order quantity is $Q = 400$ units, average inventory is
<!-- verify: unit suffix and subscripted average-inventory symbol confuse the parser; manual arithmetic gives 236 units -->
$$I_{\text{avg}} = \frac{400}{2} + 36 = 236 \text{ units}.$$
The coincidence with the numerical reorder point is incidental to these numbers; $R$ and average inventory are distinct quantities.

## Counterexample

Using the formula without the square root of lead time underestimates safety stock when lead time is long. With $\sigma = 9$, $L = 4$ and $z = 2$, correct safety stock is 36, while using $z\sigma = 18$ ignores the accumulation of variance across four periods and doubles the stockout risk relative to the stated service level.

A second failure occurs when lead times are random or correlated with demand. If supplier lead time itself has large variance, lead-time demand variance includes both demand variability over the realized lead time and variability of the lead time itself. Simply using $\sigma\sqrt{L}$ with deterministic $L$ understates risk. Similarly, if consecutive demand periods are positively correlated, the variance of the sum over $L$ periods exceeds $L\sigma^2$, so the independence assumption fails.

## Common mistakes

Students often mix time units, using a daily demand standard deviation with an annual lead time or vice versa. Convert both to the same period before applying $\sigma\sqrt{L}$. Another common error places $z\sigma\sqrt{L}$ in $R$ but forgets it in average inventory, reporting only $Q/2$.

A frequent conceptual error confuses cycle service level with fill rate. Cycle service level controls the probability of no stockout per replenishment cycle, while fill rate measures the long-run fraction of demand met immediately; the two are linked through expected shortage but are not identical. Finally, forgetting that $R$ includes lead-time demand rather than being only safety stock systematically triggers orders too early or too late.

## Related concepts

Continuous-review $(Q,R)$ policies combine EOQ order quantities with newsvendor-inspired service levels and safety stock. The square-root safety-stock formula is the basis of inventory risk pooling across sites and appears inside multi-echelon and discrete-event inventory simulations.
