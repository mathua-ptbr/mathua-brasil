# Production lot size and quantity discounts

Production lot sizing replaces instantaneous orders with a production process that builds inventory while meeting simultaneous demand. Quantity discounts replace a constant unit price with price breaks tied to order size, so total annual cost includes purchase cost and the holding cost of the higher inventory needed to qualify. Both extensions preserve the balance of fixed setup cost against holding cost but change the relevant cost expressions.

## Definition and notation

In the economic production quantity model, annual demand is $D$, daily demand rate is $d$, daily production rate is $p$ with $p > d$, setup cost is $K$ and holding cost is $h$ per unit per year. While production runs, inventory builds at net rate $p - d$, so the maximum inventory is $Q(1 - d/p)$ and average inventory is $\frac{Q}{2}(1 - d/p)$. Total annual cost is
$$TC(Q) = K\frac{D}{Q} + h\frac{Q}{2}\left(1 - \frac{d}{p}\right),$$
whose minimizer is the economic production quantity
$$Q^* = \sqrt{\frac{2DK}{h(1 - d/p)}} = \sqrt{\frac{2DKp}{h(p-d)}}.$$

For an all-units quantity discount, let $P$ be the unit purchase price, $h$ a holding rate expressed as a percent of item value and $Q$ an order size qualifying for that price. Total annual cost is
$$TC_{\text{discount}}(Q) = DP + K\frac{D}{Q} + \frac{h}{100}\frac{PQ}{2}.$$
If the discount requires a minimum order quantity $Q_{\min}$, the number of orders needed to cover annual demand is $\lceil D/Q_{\min} \rceil$.

## Assumptions and derivation

The production lot model assumes constant production and demand rates, uninterrupted production runs, no capacity interruption and linearly accumulating inventory with no backlogging. It assumes the holding cost applies to the average physical inventory, which is reduced by the factor $1 - d/p$ because some production is consumed immediately rather than stored.

Differentiating $TC(Q)$ gives
$$TC'(Q) = -\frac{KD}{Q^2} + \frac{h}{2}\left(1 - \frac{d}{p}\right).$$
Setting this to zero gives $Q^2 = 2DK/[h(1-d/p)]$ and the positive root is the EPQ. The second derivative is positive, so the critical point minimizes cost. When $p \to \infty$, the factor $1-d/p \to 1$ and the formula reduces to the EOQ square-root law.

For quantity discounts, the discount decision compares total annual costs on each price segment, not only ordering and holding costs. A discount lowers purchase cost per unit but larger qualifying orders raise holding cost and may reduce ordering cost. For each price break, the candidate optimal quantity is either the unconstrained minimizer within the interval or the interval's lower breakpoint if the unconstrained minimizer lies below it. Evaluate total cost at every candidate and choose the smallest total.

## Algorithm and worked example

For EPQ, compute $p$, $d$, $D$, $K$ and $h$, form the utilization factor $d/p$, evaluate $1-d/p$, then compute the square root and check $p > d$. For a discount schedule, list price breaks, for each break compute the economic quantity with that price and holding rate, clamp it to the break's eligible interval, then compare annual purchase plus ordering plus holding cost across all breaks.

Worked example. A production line has daily demand $d = 10$, daily production rate $p = 50$, annual demand $D = 1000$, setup cost $K = 50$ and holding cost $h = 2$ per unit per year. The economic production quantity is
$$Q^* = \sqrt{\frac{2 \times 1000 \times 50 \times 50}{2 \times (50 - 10)}} = \sqrt{\frac{5{,}000{,}000}{80}} = \sqrt{62{,}500} = 250 \text{ units}.$$

For an all-units discount with unit price $P = 20$, demand $D = 1000$, ordering cost $K = 100$, holding rate $h = 10$ percent and order size $Q = 200$, annual purchase cost is $1000 \times 20 = 20{,}000$, ordering cost is $100 \times 1000/200 = 500$ and holding cost is $(10/100) \times 20 \times 200/2 = 200$. Total annual cost is $20{,}000 + 500 + 200 = 20{,}700$.

If a discount requires a minimum order quantity $Q_{\min} = 200$ for annual demand $D = 1000$ and ordering cost $K = 100$, at least $\lceil 1000/200 \rceil = 5$ orders are needed, so the minimum annual ordering cost is $5 \times 100 = 500$.

## Counterexample

Ignoring holding cost on the discounted unit price can recommend an order size that is too large. A price reduction saves on every unit purchased, but if the qualifying quantity is much larger than demand requires, the extra holding cost and possibly leftover inventory can outweigh the purchase savings. The correct comparison includes purchase, ordering and holding cost at the same service level.

The EPQ formula also fails if production rate does not exceed demand rate. If $p \le d$, the denominator $p - d$ is zero or negative, the production factor is unbounded or invalid and inventory cannot build to cover demand during production. The model requires $p > d$ strictly.

## Common mistakes

Students confuse the EPQ factor and write $1/p$ or $1 - p/d$ instead of $1 - d/p$. Since $p > d$, only $1 - d/p$ lies in $(0,1)$ and reduces holding cost relative to EOQ. Another mistake treats a holding rate in percent as a dollar amount, forgetting to multiply by unit price $P$ and divide by 100.

With discounts, a common error compares only the unit prices across breaks instead of total annual cost. Students also apply the EOQ formula unchanged when price changes with quantity or compare an incremental discount as if it applied to all units when the schedule is all-units.

## Related concepts

Production lot sizing is the finite-production-rate version of EOQ and uses the same square-root optimization. Quantity discounts introduce piecewise cost functions and connect to dynamic lot sizing, while the tradeoff between fixed order cost and inventory holding cost reappears in $(s,S)$ policies.
