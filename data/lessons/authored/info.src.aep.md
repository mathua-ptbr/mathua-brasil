# Asymptotic equipartition property

The asymptotic equipartition property says that for an iid source the probability of a typical long sequence is approximately two to the minus n times the entropy. It explains why essentially all long outcomes carry the same information and why only about two to the nH typical sequences matter.

## Typical sequences and the AEP

Let $X_1,\dots,X_n$ be iid with finite entropy $H(X)$ bits. Define the self-information of a sequence $x^n$ by $\iota(x^n)=-\log_2 p(x^n)=\sum_{i=1}^n -\log_2 p(x_i)$. The weak law of large numbers gives
$$-\frac1n\log_2 p(X^n)\to H(X)\quad\text{in probability},$$
which is the asymptotic equipartition property. Consequently the set of sequences with $|-(1/n)\log_2 p(x^n)-H(X)|\le\epsilon$ has probability tending to one. Symbols with $p(x)=0$ never occur and are excluded from the support.

## Self-information and typical set size

The AEP says a typical sequence has probability about $2^{-nH}$ and self-information about $nH$ bits. Counting how many such sequences fit inside total probability one gives a typical set of size about $2^{nH}$. More precisely, for sufficiently large $n$ the typical set satisfies probability at least $1-\epsilon$, each member has probability in $[2^{-n(H+\epsilon)},2^{-n(H-\epsilon)}]$ and the size lies between $(1-\epsilon)2^{n(H-\epsilon)}$ and $2^{n(H+\epsilon)}$. The exponential rate $H$ is what source coding exploits.

## Empirical entropy and finite-length estimates

For a binary sequence of length $n$ with $k$ ones the empirical fraction is $k/n$ and the empirical entropy estimate is $h_2(k/n)$. The typical-set exponent at that type is $n h_2(k/n)$ bits, which is the logarithm of the size of the type class up to polynomial factors. When the empirical fraction differs from the true source parameter the exponent is governed instead by a KL divergence, the subject of Sanov's theorem.

## Derivation

For an iid source the sequence self-information is a sum of iid terms, $\iota(x^n)=\sum_{i=1}^n-\log_2 p(x_i)$, with mean $nH(X)$. The weak law of large numbers gives $-\frac1n\log_2 p(X^n)\to H(X)$ in probability, so with high probability $2^{-n(H+\epsilon)}\le p(x^n)\le2^{-n(H-\epsilon)}$. Summing the lower bound over the typical set and using total probability at most one bounds its size above by $2^{n(H+\epsilon)}$; the matching lower bound uses $\Pr(A_\epsilon^{(n)})\ge1-\epsilon$ and the upper probability bound.

## Worked example

Take a binary sequence of length $n=8$ with $k=2$ ones. Its empirical fraction is $1/4$, so the empirical entropy is
$$h_2(1/4)=-\tfrac14\log_2\tfrac14-\tfrac34\log_2\tfrac34=0.811278\text{ bits}.$$
Multiplying by the block length gives the typical-set exponent $n h_2(k/n)=8\cdot 0.811278=6.490225$ bits. For comparison, the number of such sequences is $\binom{8}{2}=28$ and $\log_2 28=4.807355$ bits, while the full type-class exponent times a polynomial factor is larger. For an iid source uniformly distributed on 4 symbols with $H=2$ bits, a typical sequence of length 5 carries about $5\cdot 2=10$ bits of self-information.

## Counterexample

The AEP requires stationarity and ergodicity in the general stationary case. Consider a non-ergodic source that with probability $1/2$ emits the constant sequence $000\dots$ and with probability $1/2$ emits $111\dots$. The single-symbol entropy is $H(X)=1$ bit, but a realized long sequence has probability $1/2$ and self-information 1 bit, so $(1/n)\log_2 p(X^n)\to 0$ rather than $-1$. The empirical entropy concentrates on 0, not on $H(X)=1$.

### Common mistake

A common error is to assert that every sequence of length $n$ has probability $2^{-nH}$ or that the typical set contains all sequences with probability above some fixed threshold. The AEP describes a set whose total probability tends to one and whose members have probabilities within an exponential window of $2^{-nH}$; atypical sequences still exist, though their total probability vanishes.

## Related concepts

This lesson follows entropy rate of stationary processes and leads to typical sets, the method of types and universal source coding.
