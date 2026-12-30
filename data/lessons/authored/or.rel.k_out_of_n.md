# Series, parallel and k-out-of-n system reliability

A $k$-out-of-$n$ system works when at least $k$ of its $n$ components work. This single family includes series systems ($k = n$), parallel systems ($k = 1$) and majority voting systems ($k$ slightly above half). For identical independent components with common reliability $p$, the system reliability is a binomial tail probability. Expected working component count follows from linearity of expectation even when components differ.

## Definition and notation

Let $n \ge 1$ components have independent working probabilities $p_i$. A $k$-out-of-$n$ system operates if at least $k$ components operate. For identical components with common probability $p$, the number working is $X \sim \mathrm{Binomial}(n,p)$ and system reliability is
$$R_{k,n}(p) = \Pr(X \ge k) = \sum_{i=k}^{n} \binom{n}{i} p^i (1-p)^{n-i}.$$
Cases include $k = n$ giving $p^n$ (series) and $k = 1$ giving $1-(1-p)^n$ (parallel). A majority system on $n$ components requires $k = \lfloor n/2 \rfloor + 1$ working components. The maximum number of component failures the system tolerates is $n - k$.

The expected number of working components is
$$\mathbb{E}[X] = \sum_{i=1}^{n} p_i,$$
which reduces to $np$ when all components have the same probability $p$. For percent reliability $p_{\%}$, probability is $p = p_{\%}/100$.

## Assumptions and derivation

The binomial reliability formula assumes components are independent, identical and have constant working probability $p$ over the mission. It assumes system success depends only on the count of working components, not on their positions or identities. If components have different reliabilities, the Poisson-binomial distribution or direct subset summation is required rather than a single binomial formula. If failures are correlated, binomial independence fails.

To derive $R_{k,n}(p)$, sum probabilities of disjoint events that exactly $i$ components work. There are $\binom{n}{i}$ ways to choose which $i$ components work, each configuration has probability $p^i(1-p)^{n-i}$ by independence and identical probability and system success is the union over $i = k,\dots,n$ of these disjoint events. Summing gives the binomial tail formula.

Boundary cases follow directly: for $k = 0$ the sum includes $i=0$ and totals one, for $k = n$ only the all-working configuration remains with probability $p^n$ and for $k=1$ the complement is the all-failed event of probability $(1-p)^n$. Linearity of expectation gives $\mathbb{E}[X] = \sum_i \mathbb{E}[X_i] = \sum_i p_i$ without any independence assumption, because expectation of a sum is always additive.

The majority threshold $k = \lfloor n/2 \rfloor + 1$ is the smallest integer strictly greater than $n/2$, ensuring more working than failed components. For odd $n = 2m+1$, $k = m+1$; for even $n = 2m$, a strict majority requires $m+1$ while an at-least-half rule would allow ties at $m$.

## Algorithm and worked example

Identify $n$ and required $k$, verify or assume identical independent component probability $p$, then sum binomial terms from $i = k$ to $n$ using combinations, powers $p^i$ and $(1-p)^{n-i}$. For expected working components, multiply $n$ by $p$ when identical. For failure tolerance, subtract $k$ from $n$. Use enough precision or exact arithmetic when probabilities are close to boundaries.

Worked example. A 2-out-of-3 system has $n = 3$ identical independent components with working probability $p = 0.80$. Its reliability is
$$R_{2,3}(0.8) = \binom{3}{2}(0.8)^2(0.2) + \binom{3}{3}(0.8)^3 = 3 \times 0.64 \times 0.2 + 0.512 = 0.384 + 0.512 = 0.896.$$
Thus the system works with probability 0.8960.

If a system has $n = 50$ independent components each working with probability 90 percent, expected working count is
$$\mathbb{E}[X] = 50 \times 0.90 = 45.00 \text{ components}.$$

For a majority system on $n = 7$ components, the minimum required working count is $k = \lfloor 7/2 \rfloor + 1 = 4$, so the system tolerates up to
$$7 - 4 = 3 \text{ component failures}.$$

## Counterexample

A 2-out-of-3 system with heterogeneous components cannot use a single binomial sum with a common $p$. Suppose components have reliabilities 0.9, 0.8 and 0.5. The system works if exactly two or all three work, with probability
$$p_1p_2(1-p_3) + p_1(1-p_2)p_3 + (1-p_1)p_2p_3 + p_1p_2p_3.$$
Substituting the three reliabilities gives
$$0.9 \times 0.8 \times 0.5 + 0.9 \times 0.2 \times 0.5 + 0.1 \times 0.8 \times 0.5 + 0.9 \times 0.8 \times 0.5 = 0.36 + 0.09 + 0.04 + 0.36 = 0.85.$$
Using a common average $p = (0.9+0.8+0.5)/3 \approx 0.7333$ in the binomial formula $3p^2-2p^3$ gives about 0.8244, which differs from 0.85, so treating heterogeneous components as identical is invalid.

A second counterexample to independence is correlated failure. If three components are in a 2-out-of-3 arrangement but share a common power supply that fails with probability 0.1, then system reliability is bounded by 0.9 times the conditional reliability, potentially much lower than the independent calculation. The binomial model ignores common-cause failures.

## Common mistakes

Students often write the sum starting at $i = k-1$ or use strict inequality, which shifts the threshold by one. For 2-out-of-3, terms $i=2$ and $i=3$ only, not $i=1$. Another mistake computes reliability as $\binom{n}{k}p^k(1-p)^{n-k}$ alone, counting only exactly $k$ working components and omitting configurations with more than $k$ working.

A common conceptual error assumes expected number of working components is $n$ times reliability or that linearity of expectation requires independence. Linearity holds regardless, but variance and system reliability need dependence structure. Finally, students confuse failure tolerance $n-k$ with allowed failed components before system failure and with $k-1$ in majority definitions.

## Related concepts

The $k$-out-of-$n$ model generalizes series and parallel coherent systems and uses the binomial distribution. Its reliability derivative connects to Birnbaum importance for voting systems and its structure under dependence connects to fault-tree common-cause analysis and reliability block diagrams.
