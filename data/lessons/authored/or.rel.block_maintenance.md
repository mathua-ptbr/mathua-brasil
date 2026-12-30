# Block replacement and inspection policies

Block replacement replaces every item in a group at fixed calendar intervals $T$, regardless of whether individual items failed in between. Inspection policies check equipment periodically to detect failures that are not self-announcing. Both are preventive maintenance schedules whose economic performance is measured by long-run cost per unit time. Fixed blocks simplify planning and spare-parts pooling but can waste remaining life, while inspections trade inspection cost against downtime from undetected failures.

## Definition and notation

In block replacement, a group of identical items is replaced every $T$ periods. Preventive replacement of the block costs $c_p$ and any failures between scheduled replacements incur repair or failure cost $c_f$ each. If $f$ is the expected number of failures during a block, expected cost per block is $c_p + c_f f$ and long-run cost per period is
$$c_{\text{block}}(T) = \frac{c_p + c_f f}{T}.$$
When failures occur as a Poisson process with rate $\lambda$ per period, expected failures in a block of length $T$ are $f = \lambda T$, giving $c_{\text{block}} = c_p/T + c_f \lambda$; increasing $T$ always lowers the preventive term when failure rate is constant, while failure cost per period is constant.

For scheduled inspections over a finite horizon $H$, inspections occur at times $T, 2T, \dots$ not exceeding $H$. The number of inspections is $\lfloor H/T \rfloor$ and total inspection cost with cost $c_i$ per inspection is
$$\lfloor H/T \rfloor c_i.$$
Similarly, preventive replacements every $T$ periods over horizon $H$ cost $\lfloor H/T \rfloor c_p$.

## Assumptions and derivation

Block replacement assumes replacement restores items to as-good-as-new condition, block intervals are deterministic and known, all items in the block are replaced simultaneously, failure costs are additive and no economies of scale beyond block scheduling. The simple failure-count formula $c_{\text{block}} = (c_p + c_f f)/T$ assumes independence between block cost expectation and interval length in the sense that $f$ is expected failures per block; if failures follow a renewal process with aging, $f$ depends nonlinearly on $T$ and must be computed from the lifetime distribution. Inspection policies assume inspections perfectly detect failures, downtime costs are proportional to delay or counted per failure and inspection intervals are fixed in advance.

The block cost rate derivation is renewal-reward applied to deterministic block cycles. Each block of length $T$ incurs expected cost $c_p + c_f f$, so the long-run average cost per period is expected block cost divided by block length $T$. For constant failure rate, failures form a Poisson process by memorylessness, superposition or exponential interarrivals, so the number of failures in disjoint intervals is independent and expected count in length $T$ equals $\lambda T$. Then
$$c_{\text{block}}(T) = \frac{c_p + c_f \lambda T}{T} = \frac{c_p}{T} + c_f \lambda.$$
This expression decreases to constant $c_f \lambda$ as $T \to \infty$, reflecting that with constant hazard, preventive block replacement adds cost without reducing failure rate; with increasing failure rate, block replacement may reduce failures and produce an interior optimum.

For finite-horizon inspection counts, scheduled times are positive multiples of $T$: $T, 2T, \dots, mT$ with $mT \le H < (m+1)T$. Thus $m = \lfloor H/T \rfloor$ and total cost is $m c_i$. This floor formula counts inspections strictly after time zero and at or before $H$. If an inspection at time zero is also performed, the count increases by one; conventions must be stated explicitly.

## Algorithm and worked example

For a finite horizon, compute $\lfloor H/T \rfloor$ and multiply by the per-event cost for inspections or preventive replacements. For infinite-horizon block replacement, compute expected failures per block from the failure model, form expected cost per block and divide by block length. To optimize $T$ over candidate values, evaluate cost rate on a grid or differentiate when $f(T)$ is differentiable; for constant failure rate check whether reducing $T$ ever helps and for increasing hazard balance $c_p/T$ against declining $f(T)/T$.

Worked example. A block replacement policy replaces all items every $T = 12$ periods. Preventive replacement costs $c_p = 120$ and $f = 3$ expected failures occur during a block at cost $c_f = 80$ each. Expected cost per block is $120 + 80 \times 3 = 360$, so the long-run average cost per period is
$$\frac{360}{12} = 30.00 \text{ per period}.$$

An inspection policy checks equipment every $T = 15$ periods over a horizon $H = 100$, with inspection cost $c_i = 40$ each. Inspections occur at $15, 30, 45, 60, 75, 90$, which is $\lfloor 100/15 \rfloor = 6$ inspections, for total cost
$$6 \times 40 = 240.$$
A block preventive replacement schedule over the same horizon with interval $T = 20$ and cost $c_p = 50$ has $\lfloor 100/20 \rfloor = 5$ replacements costing
$$5 \times 50 = 250.$$

## Counterexample

Block replacement can be more expensive than age replacement when items have increasing failure rates and failures are expensive. Suppose a component wears out predictably, so replacing it just before failure avoids most failure cost. Block replacement at a long interval lets many units fail before the block ends, while shortening the block replaces many still-healthy units and pays preventive cost repeatedly. Age replacement replaces each unit at its own optimal age and can exploit the hazard curve that block replacement ignores.

A second counterexample is using the simple formula $c_{\text{block}} = c_p/T + c_f \lambda$ when the failure rate is not constant. For a bathtub or Weibull hazard, failures within a block do not occur as a Poisson process and $f \neq \lambda T$; ignoring aging can recommend an overly long block interval that causes excessive failures. Similarly, counting inspections with $\lceil H/T \rceil$ instead of $\lfloor H/T \rfloor$ overstates cost when $H$ is not a multiple of $T$; for $H=100$ and $T=15$, ceiling gives 7 while scheduled times 15 through 90 give 6 (time 105 exceeds horizon).

## Common mistakes

Students often confuse cost per cycle with cost per unit time and forget to divide expected block cost by block length $T$. Another common error counts a failure cost at every scheduled block end even when preventive replacement is performed or omits failure costs between blocks.

A frequent mistake uses ceiling instead of floor for finite-horizon schedules and counts an inspection beyond the horizon. In block replacement optimization, students assume the longest possible interval is always best even when hazard increases with age and failures become more frequent. Finally, mixing conventions about whether time zero is an inspection time changes counts by one and must be handled explicitly.

## Related concepts

Block replacement and inspection policies build on the renewal-reward theorem and reliability lifetime distributions. They connect to age replacement, where each unit is replaced at a chosen age rather than on common blocks and to periodic-review maintenance and spare-parts planning under finite horizons.
