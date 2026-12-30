# Inverse-transform and acceptance-rejection sampling

Stochastic simulation generates random variates from specified distributions using uniform pseudorandom numbers. The inverse-transform method maps a uniform variate through the inverse cumulative distribution function and is exact for continuous distributions. Acceptance-rejection sampling instead proposes from an easy envelope distribution and accepts proposals with probability proportional to the target-to-envelope ratio, producing exact draws when an envelope dominates the target.

## Definition and notation

Let $U \sim \mathrm{Uniform}(0,1)$ be a continuous uniform random variate and let $F$ be a cumulative distribution function. For a continuous distribution with strictly increasing $F$, the inverse-transform variate is
$$X = F^{-1}(U),$$
which satisfies $\Pr(X \le x) = \Pr(F^{-1}(U) \le x) = \Pr(U \le F(x)) = F(x)$. For an exponential distribution with rate $\lambda > 0$, $F(x) = 1 - e^{-\lambda x}$ for $x \ge 0$ and solving $U = 1 - e^{-\lambda X}$ gives
$$X = -\frac{\ln(1-U)}{\lambda} = -\frac{\ln U}{\lambda}$$
because $1-U$ has the same uniform distribution as $U$.

For a discrete uniform distribution on integers $\{1, \dots, n\}$, the inverse CDF maps $U$ to
$$X = \left\lceil n U \right\rceil.$$
For a discrete general distribution with CDF values $F_1 < F_2 < \dots < F_n$, generate $U$ and choose the smallest $k$ with $U \le F_k$.

In acceptance-rejection, suppose target density is $f(x)$ and proposal density $g(x)$ satisfies $f(x) \le M g(x)$ for some constant $M \ge 1$ and all $x$ in the support. Draw proposal $Y \sim g$, draw $U \sim \mathrm{Uniform}(0,1)$ independently and accept if $U \le f(Y)/(M g(Y))$. The acceptance probability is $1/M$. If each proposal succeeds with probability $p$, the expected number of proposals to obtain $r$ acceptances is $r/p$.

## Assumptions and derivation

Inverse-transform sampling assumes the CDF is known and invertible either analytically or by numerical root finding and that a reliable uniform generator with independent uniform values is available. For discrete distributions the inverse CDF is a step function with explicit boundary conventions to avoid mapping $U = 0$ to index zero. Acceptance-rejection assumes $f(x) \le M g(x)$ everywhere on the support, proposals can be drawn easily from $g$ and acceptance decisions use independent uniforms. It does not require knowing the normalizing constant of $f$ if the ratio is bounded.

The inverse-transform proof is the probability integral transform. For continuous $F$, $\Pr(X \le x) = \Pr(F^{-1}(U) \le x)$. Applying increasing $F$ to both sides gives $\Pr(U \le F(x)) = F(x)$ since $U$ is uniform on $(0,1)$. For a continuous increasing CDF this proves exactness. For exponential, $1-U$ and $U$ have identical uniform distribution on $(0,1)$, so both $-\ln(1-U)/\lambda$ and $-\ln U/\lambda$ are valid. For discrete uniform, intervals of length $1/n$ map to integers $1,\dots,n$: $\{U : (k-1)/n < U \le k/n\}$ corresponds to $X = k$, which is exactly $\lceil nU \rceil$ for $U \in (0,1]$.

Acceptance-rejection correctness follows by computing conditional distribution of accepted $Y$. For any measurable set $A$, the probability that a single proposal is accepted with $Y \in A$ is
$$\int_A \int_0^{f(y)/(Mg(y))} du\, g(y)\,dy = \int_A \frac{f(y)}{M}\,dy.$$
Integrating over all $y$ gives acceptance probability $1/M$ and dividing by $1/M$ yields accepted density $f(y) = M \cdot f(y)/M$, proving accepted draws follow target $f$. The acceptance probability is $1/M$ independent of the normalization of $f$ when constants are absorbed into $M$. For Bernoulli acceptance probability $p$, number of trials to $r$ successes follows negative binomial with mean $r/p$.

## Algorithm and worked example

For inverse-transform, draw $U$ from the uniform generator, evaluate $F^{-1}(U)$ analytically or by binary search on tabulated CDF values and return $X$. For acceptance-rejection, draw $Y$ from proposal $g$, draw independent $U$ and accept if $U \le f(Y)/(Mg(Y))$, otherwise repeat; track acceptance rate to monitor efficiency. For fixed desired number of acceptances, expected proposals can be planned from acceptance probability.

Worked example. For an exponential distribution with rate $\lambda = 2$ and uniform draw $U = 0.25$, the inverse-transform variate is
$$X = -\frac{\ln(0.25)}{2} = \frac{1.3863}{2} \approx 0.6931.$$

For discrete uniform sampling on integers 1 through 20 with $U = 0.37$, the generated value is
$$X = \lceil 20 \times 0.37 \rceil = \lceil 7.40 \rceil = 8.$$

For acceptance-rejection with acceptance probability $p = 25$ percent and a requirement of $r = 5$ accepted samples, expected proposals are
$$\frac{r}{p} = \frac{5}{0.25} = 20.00.$$

## Counterexample

Acceptance-rejection fails if the envelope constant is chosen too small so $M g(x) < f(x)$ somewhere. Suppose target density $f(x) = 2x$ on $[0,1]$ and proposal uniform $g(x)=1$ with $M = 1.5$. At $x = 0.9$, $f(0.9) = 1.8 > 1.5 \cdot 1 = 1.5$, so the ratio exceeds one and the acceptance test can accept with probability above one or fail to normalize correctly. Correct envelope needs $M \ge \max_x f(x)/g(x) = 2$. A too-small $M$ biases the accepted distribution toward regions where the ratio was under-covered.

A second counterexample concerns discrete inversion boundaries. For uniform on $\{1,\dots,5\}$ with $U = 0.2$, naive $1 + \lfloor nU \rfloor = 1 + \lfloor 1 \rfloor = 2$, while $\lceil nU \rceil = \lceil 1 \rceil = 1$; at exact boundary $U = k/n$, floor and ceil conventions differ and must assign probability $1/n$ to each point without overlap. Also if a pseudo-random generator can return exact zero, $-\ln U$ is infinite; robust implementations avoid zero or use $1-U$.

## Common mistakes

Students often forget that inverse-transform for discrete distributions uses intervals based on cumulative probabilities and must choose the smallest $k$ with $F_k \ge U$; using floor without care misallocates boundary points. Another mistake confuses rate $\lambda$ with mean $1/\lambda$ in the exponential formula, writing $-\lambda \ln U$ instead of $-\ln U/\lambda$.

In acceptance-rejection, a frequent mistake counts accepted proposals instead of total proposals or forgets that efficiency scales as $1/M$, so a loose envelope is correct but slow. Students also use the same uniform variate for proposal and acceptance decision, which correlates them and breaks the proof; the two uniforms must be independent. Finally, not checking support bounds can allow proposals outside the target support and distort accepted samples.

## Related concepts

Inverse-transform sampling uses probability integral transforms and uniform pseudorandom numbers. Acceptance-rejection sampling provides alternatives when inversion is hard and connects to Monte Carlo integration. These samplers feed discrete-event simulation event generation and variance-reduction methods such as antithetic variates and stratified sampling.
