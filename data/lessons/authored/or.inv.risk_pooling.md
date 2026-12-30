# Inventory risk pooling and square-root consolidation

Consolidating demand from several independent locations into one pooled inventory reduces total safety stock because independent random fluctuations cancel partially when demand is aggregated. The standard deviation of a sum of independent variables grows with the square root of the number of terms, while the sum of individual standard deviations grows linearly. The difference is the square-root consolidation benefit that makes centralized inventory attractive.

## Definition and notation

Suppose there are $k$ independent sites, each with identical demand mean $\mu$ per period and standard deviation $\sigma$ per period. Under pooling, total demand has mean $k\mu$, variance $k\sigma^2$ and standard deviation $\sqrt{k}\sigma$. With safety factor $z$, separate safety stock at all sites is
$$SS_{\text{sep}} = k z \sigma,$$
while pooled safety stock is
$$SS_{\text{pool}} = z \sigma \sqrt{k}.$$
The safety-stock saving is
$$\Delta SS = z\sigma(k - \sqrt{k}).$$
The coefficient of variation of pooled demand is
$$CV_{\text{pool}} = \frac{\sigma\sqrt{k}}{k\mu} = \frac{\sigma}{\mu\sqrt{k}},$$
and in percent it is $100\sigma/(\mu\sqrt{k})$.

## Assumptions and derivation

Risk pooling assumes demands at sites are independent, identically distributed with finite variance and served at the same cycle service level. It assumes the pooled stock can be reallocated to any site at negligible transportation or lead-time penalty and that demand distributions are stationary. If demands are correlated, covariance terms change the variance of the pooled total.

For independent random variables, variance adds:
$$\operatorname{Var}\left(\sum_{i=1}^k D_i\right) = \sum_{i=1}^k \operatorname{Var}(D_i) = k\sigma^2.$$
Taking square roots gives pooled standard deviation $\sigma\sqrt{k}$. Safety stock at a common service level is proportional to standard deviation, yielding $z\sigma\sqrt{k}$ for the pooled system. Comparing with $k z\sigma$ proves pooling never increases safety stock when $k \ge 1$ and independence holds and the saving grows approximately linearly in $k$ because $k - \sqrt{k}$ grows with $k$.

The pooled coefficient of variation follows from dividing pooled standard deviation by pooled mean. As $k$ increases, the coefficient of variation shrinks by a factor $1/\sqrt{k}$, quantifying how aggregation improves forecast stability and reduces relative variability.

## Algorithm and worked example

To evaluate pooling, estimate each site's demand mean and standard deviation, check independence or estimate cross-correlations, compute pooled variance, multiply by the square root for pooled standard deviation, then apply the safety factor to obtain pooled safety stock. Compare pooled safety stock with the sum of separate site safety stocks at the same service level and check transportation and lead-time costs that pooling may add.

Worked example. A firm consolidates $k = 9$ identical independent sites, each with demand standard deviation $\sigma = 20$ units and safety factor $z = 2$. Separate safety stock would be
$$SS_{\text{sep}} = 9 \times 2 \times 20 = 360 \text{ units}.$$
Pooled safety stock is
$$SS_{\text{pool}} = 2 \times 20 \times \sqrt{9} = 40 \times 3 = 120 \text{ units}.$$
The pooling saving is $360 - 120 = 240$ units, matching $z\sigma(k-\sqrt{k}) = 40(9-3) = 240$.

For a coefficient-of-variation example, suppose $k = 4$ sites each have mean $\mu = 100$ and standard deviation $\sigma = 30$. Pooled mean is 400 and pooled standard deviation is $30\sqrt{4} = 60$, so pooled coefficient of variation is $60/400 = 0.15$ or 15 percent. The formula gives $100 \times 30/(100\sqrt{4}) = 15$ percent.

## Counterexample

Perfect positive correlation destroys pooling benefits. Suppose all $k$ sites experience demand shocks together so $\operatorname{Corr}(D_i,D_j) = 1$. Then pooled variance is $k^2\sigma^2$ and pooled standard deviation is $k\sigma$, equal to the sum of separate standard deviations. Pooled safety stock is $z k\sigma$, identical to separate safety stock, so the square-root saving vanishes.

A second counterexample is pooling safety stock without accounting for increased lead time or transportation cost from a central warehouse to remote sites. Centralization may reduce safety stock by 240 units yet increase expedited shipping cost or extend effective lead time, raising total cost. Risk pooling reduces inventory risk but is not automatically cost minimizing.

## Common mistakes

Students frequently take the square root of the average variance incorrectly or apply $\sqrt{k}$ to the mean demand rather than to total variance. Pooled mean is $k\mu$, not $\sqrt{k}\mu$. Another common mistake compares pooled safety stock with a single site's safety stock rather than the sum over all $k$ sites.

A related error assumes pooling yields the same percentage reduction at every service level or demand distribution. The square-root factor applies to standard deviation under independence and identical distributions; differences in site means, variances or service levels require weighting and variance aggregation rather than a simple factor.

## Related concepts

Risk pooling builds on variance of sums of independent random variables and on the safety-stock formula for $(Q,R)$ policies. It connects to multi-echelon supply chains, where pooling occurs at echelons and to newsvendor-style centralization decisions when demand distributions differ across sites.
