# Renewal-reward theorem and age replacement

Renewal processes model systems that return to a statistically fresh state after random lifetimes. The renewal-reward theorem states that the long-run average reward per unit time equals expected reward per cycle divided by expected cycle length, provided cycles are independent and identically distributed. Age replacement applies this theorem to maintenance decisions that replace a unit at a fixed age or upon failure, trading preventive cost against failure cost.

## Definition and notation

Let $L_1, L_2, \dots$ be independent identically distributed positive interarrival or cycle lengths with finite mean $\mathbb{E}[L] > 0$. At each renewal epoch $k$, a reward $R_k$ is earned with finite mean $\mathbb{E}[R]$, where pairs $(L_k, R_k)$ are independent and identically distributed across cycles. The renewal-reward theorem states that the long-run reward rate is almost surely
$$\lim_{t \to \infty} \frac{\text{total reward up to } t}{t} = \frac{\mathbb{E}[R]}{\mathbb{E}[L]}.$$
For a deterministic renewal interval $L$ and reward $R$, by time horizon $t$ the number of completed renewals is $\lfloor t/L \rfloor$ and cumulative reward is $\lfloor t/L \rfloor R$.

In age replacement, a unit is replaced preventively at age $T$ if it survives that long or at failure if it fails earlier. Let $q \in (0,1)$ be the probability of surviving one period, independent across periods. The probability of surviving $T$ periods is $q^T$, so probability of failure before $T$ is $1-q^T$. If preventive replacement costs $c_p$ and failure replacement costs $c_f$, expected cost per cycle is
$$\mathbb{E}[C] = c_f(1-q^T) + c_p q^T.$$
Expected cycle length in periods is
$$\mathbb{E}[\tau] = \sum_{t=0}^{T-1} q^t = \frac{1 - q^T}{1 - q},$$
so the long-run average replacement cost per period is $\mathbb{E}[C]/\mathbb{E}[\tau]$.

## Assumptions and derivation

The renewal-reward theorem assumes cycle lengths and rewards are independent and identically distributed across cycles, cycle lengths are positive with finite mean $> 0$ and expected absolute reward is finite. It assumes rewards are counted at renewal epochs or linearly within cycles in a stationary way. Age replacement assumes the lifetime distribution is known, replacements restore a new unit with identical independent lifetime distribution, costs are constant and there is no discounting.

The renewal-reward proof uses the strong law of large numbers. Let $N(t)$ be the number of completed renewals by time $t$. Then total reward up to time $t$ is $\sum_{k=1}^{N(t)} R_k$ up to a negligible partial cycle reward and total time is $\sum_{k=1}^{N(t)} L_k$ plus residual time. Dividing numerator and denominator by $N(t)$ gives
$$\frac{\sum_{k=1}^{N(t)} R_k}{\sum_{k=1}^{N(t)} L_k} \to \frac{\mathbb{E}[R]}{\mathbb{E}[L]}$$
by the law of large numbers and the random index $N(t) \to \infty$ as $t \to \infty$ allows the limit to pass through. Thus time-average reward converges to the ratio of expectations, not the expectation of the ratio $R/L$.

For age replacement, the cycle ends at $\min(T_\text{failure}, T)$. Survival through $T$ periods means the unit reaches planned replacement and costs $c_p$; failure in one of the first $T$ periods costs $c_f$. The expected number of periods lasted is the sum over $t = 0, \dots, T-1$ of the probability that the unit survives beyond period $t$, which is $\sum_{t=0}^{T-1} q^t$. Dividing expected cycle cost by expected cycle length yields the renewal-reward cost rate.

## Algorithm and worked example

For deterministic cycles, compute completed renewals $\lfloor t/L \rfloor$ and multiply by reward per renewal. For stochastic renewal-reward, compute expected reward per cycle and expected cycle length separately using probability generating sums, then divide. For age replacement, compute survival probability $q^T$, expected cycle cost, expected cycle length as a truncated geometric sum and their ratio; compare candidate ages $T$ to minimize long-run cost.

Worked example. A machine overhaul cycle repeats independently, yielding reward $R = 300$ at each renewal and lasting $L = 25$ periods on average. The renewal-reward long-run rate is
$$\frac{R}{L} = \frac{300}{25} = 12.00 \text{ reward units per period}.$$

For an age replacement policy, suppose preventive replacement costs $c_p = 40$, failure replacement costs $c_f = 400$, replacement age is $T = 3$ periods and each period survival probability is $q = 0.90$. Survival through three periods has probability $0.90^3 = 0.7290$. Expected cost per cycle is
$$400(1 - 0.7290) + 40(0.7290) = 400 \times 0.2710 + 40 \times 0.7290 = 108.40 + 29.16 = 137.56.$$
Expected cycle length is
$$\frac{1 - 0.7290}{1 - 0.90} = \frac{0.2710}{0.10} = 2.7100 \text{ periods}.$$
The long-run replacement cost rate is
$$\frac{137.56}{2.7100} \approx 50.76 \text{ cost units per period}.$$

For deterministic renewals with reward $R = 25$ every $L = 15$ periods, cumulative reward by time $t = 100$ is
$$\left\lfloor \frac{100}{15} \right\rfloor \times 25 = 6 \times 25 = 150.$$

## Counterexample

Renewal-reward fails if cycle lengths are not identically distributed or if rewards depend on calendar time rather than cycle index. Suppose a contractor replaces a part after each failure and parts come from batches with increasing quality so later cycles are longer and cheaper. Averaging early short expensive cycles and later long cheap cycles does not equal $\mathbb{E}[R]/\mathbb{E}[L]$ from any single stationary distribution; the long-run time average is dominated by the longer later cycles. The theorem requires stationarity or regeneration with identical cycles.

A second counterexample concerns using the wrong reward rate when cost and length are correlated within a cycle. If expensive failures tend to happen on shorter cycles or cheaper preventive replacements happen on longer cycles, the long-run rate is expected reward divided by expected length, not average of per-cycle ratios $R_k/L_k$. By Jensen-type effects these differ. For example a cycle that is always zero length with high reward is ruled out by positivity, but different cycle ratios weighted by time yield the ratio of expectations.

## Common mistakes

Students often divide per-cycle cost by per-cycle length incorrectly or use the average cycle length in the wrong unit. Convert both numerator and denominator to the same period units and remember $\mathbb{E}[\tau]$ is expected length, not maximum age $T$ or failure time distribution mean.

Another mistake in age replacement omits the geometric sum for expected cycle length and substitutes $T$, which overstates cycle length because many units fail before $T$. Students also use $q^T$ as failure probability instead of survival probability, reversing preventive and failure cost weights. Finally, in deterministic renewal counting, they use ceiling rather than floor for completed renewals by time $t$; at time exactly $t = mL$, a renewal occurs at the endpoint but floor counts $m$ completed cycles.

## Related concepts

The renewal-reward theorem connects renewal theory and long-run average cost to reliability and maintenance optimization. Age replacement extends it to decisions balancing preventive and failure costs and block replacement applies similar cycle accounting with fixed replacement schedules. Weibull lifetime models convert hazard shapes into survival probabilities $q^T$.
