# Single-period newsvendor model and critical fractile

The newsvendor model decides how many units of a perishable or single-season item to order before random demand is observed. Ordering too little forfeits profitable sales, while ordering too much leaves unsold units worth only salvage value. The optimal order quantity is the smallest quantity whose cumulative demand probability reaches the critical fractile of underage cost relative to total marginal mismatch cost.

## Definition and notation

A single selling period has random demand $D$ with known distribution and cumulative distribution function $F$. The seller orders $Q$ units before demand is realized at unit cost $c$. Each unit sold earns price $p$ and each unsold unit is salvaged for $s$, with $u = p - c > 0$ as underage profit per unit and $o = c - s > 0$ as overage loss per unit. Profit for demand $D$ and order $Q$ is
$$\Pi(Q,D) = p\min(Q,D) + s\max(Q-D,0) - cQ.$$
The critical fractile is
$$\frac{C_u}{C_u + C_o} = \frac{p - c}{(p - c) + (c - s)} = \frac{p - c}{p - s}.$$
For continuous demand, $Q^*$ satisfies $F(Q^*) = (p-c)/(p-s)$. For discrete integer demand, $Q^*$ is the smallest integer $Q$ with $F(Q) \ge (p-c)/(p-s)$.

## Assumptions and derivation

The model assumes a single period with no replenishment, known demand distribution, constant unit cost, price and salvage value and linear shortage and excess costs. It assumes unmet demand is lost rather than backordered and that all unsold units receive salvage value $s$ with no disposal cost. It also assumes the seller is risk neutral and maximizes expected profit.

Consider increasing the order from $Q-1$ to $Q$. The extra unit earns $p - c$ if demand is at least $Q$ and loses $c - s$ if demand is at most $Q-1$ after salvage. The expected marginal profit is
$$\Delta(Q) = (p-c)\Pr(D \ge Q) - (c-s)\Pr(D \le Q-1).$$
Expected profit increases while $\Delta(Q) > 0$. Rewriting with $\Pr(D \ge Q) = 1 - F(Q-1)$ shows that the threshold occurs when $F(Q-1) \le (p-c)/(p-s) \le F(Q)$. Thus the optimal discrete order quantity is the smallest $Q$ with $F(Q)$ at least the critical fractile.

For discrete uniform demand on the integers $1,\dots,N$, each value has probability $1/N$. The expected overage cost per unit of overage cost $c_o$ is
$$c_o \mathbb{E}[(Q-D)^+] = c_o \sum_{d=1}^{Q} \frac{Q-d}{N} = c_o \frac{Q(Q-1)}{2N}.$$
This formula is useful for checking the expected cost of leftover stock at a chosen order.

## Algorithm and worked example

Compute underage profit $C_u = p-c$ and overage loss $C_o = c-s$, form the critical fractile $C_u/(C_u+C_o)$, then invert the demand CDF: for continuous demand solve $F(Q)=$ fractile, while for discrete demand find the smallest $Q$ whose cumulative probability is at least the fractile. Evaluate expected profit or expected mismatch cost at candidate quantities to confirm rounding.

Worked example. A retailer buys at cost $c = 8$, sells at price $p = 15$ and salvages unsold units at $s = 3$. Then $C_u = 15 - 8 = 7$ and $C_o = 8 - 3 = 5$, so the critical fractile is
$$\frac{C_u}{C_u + C_o} = \frac{7}{7 + 5} = \frac{7}{12} \approx 0.5833.$$
If demand is equally likely on integers 1 through 60, the optimal quantity is the smallest $Q$ with $Q/60 \ge 7/12$, namely
$$Q^* = \left\lceil 60 \times \frac{7}{12} \right\rceil = \left\lceil 35 \right\rceil = 35.$$

If demand is uniform on 1 through 50, order quantity is 20 and overage cost is $c_o = 4$ per unsold unit, then expected leftover units are $20 \times 19/(2 \times 50) = 3.8$ and expected overage cost is $4 \times 3.8 = 15.20$.

## Counterexample

If the salvage value exceeds the purchase cost, the overage "loss" $c-s$ becomes negative, so ordering an extra unit earns money even when demand is low. The critical ratio $(p-c)/(p-s)$ can exceed one and the standard formula no longer yields a finite interior order; the optimal order covers the maximum possible demand. Similarly, if price is below cost ($p \le c$), underage profit is nonpositive and the optimal order is zero rather than the fractile solution.

Another counterexample is using expected demand as the order quantity when costs are asymmetric. With $c=8$, $p=15$, $s=3$ and mean demand 30, the fractile is 0.5833, so a symmetric demand distribution with median near 30 may justify a quantity above the mean. Ordering exactly the mean ignores the asymmetric marginal tradeoff between underage and overage.

## Common mistakes

Students often confuse the critical fractile with the in-stock probability target or swap underage and overage costs. The numerator must be underage profit $p-c$ and the denominator is $p-s$, which equals $C_u + C_o$.

A common discrete-demand error uses $F(Q-1)$ instead of the smallest $Q$ with $F(Q)$ meeting the fractile and forgets to round upward. In continuous demand, students plug the fractile into the demand distribution as a quantity rather than inverting the CDF to find the quantile. Finally, omitting salvage from the denominator underprices overage cost.

## Related concepts

The newsvendor model is a stochastic inventory optimization problem built on expected value and calculus or finite differences. Its critical fractile reappears in base-stock policies, continuous-review safety stock and multi-echelon service-level targets, while risk pooling changes the demand distribution but not the fractile logic.
