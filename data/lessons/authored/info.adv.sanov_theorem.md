# Sanov's theorem and large-deviation exponents

Sanov's theorem quantifies the exponential rarity of empirical distributions that differ from the true source law. It identifies KL divergence as the large-deviation rate function and explains why the method of types governs probability events on sequences.

## Sanov's theorem and empirical distributions

Let $X_1,\dots,X_n$ be iid draws from a distribution $Q$ on a finite alphabet $\mathcal X$ and let $P_{X^n}$ be the empirical distribution. Sanov's theorem states that for any set $E$ of probability distributions whose closure lies in the interior of the simplex,
$$-\frac1n\log_2 Q^n\left\{x^n:P_{x^n}\in E\right\}\longrightarrow \min_{P\in E}D(P\Vert Q),$$
where the exponent is in bits. Equivalently $Q^n(P_{x^n}\approx P)\approx 2^{-nD(P\Vert Q)}$ up to polynomial factors. The minimum KL divergence rate is nonnegative and equals zero only when the true law $Q$ itself belongs to $E$.

## Large-deviation exponent and type counting

The proof combines method-of-types counting with the polynomial bound on the number of types. Each type $P$ has class probability $Q^n(T(P))$ between $2^{-nD(P\Vert Q)}/(n+1)^m$ and $2^{-nD(P\Vert Q)}$ for an alphabet of size $m$. Summing over the set $E$ of allowed types picks up at most polynomially many terms, so the type nearest to $Q$ in KL divergence dominates the exponential decay. This is the discrete large-deviation principle with speed $n$ and rate function $D(\cdot\Vert Q)$.

## Sanov in bits and nats

Changing the logarithm base multiplies the rate function by a constant. In bits the exponent satisfies $Q^n(E)\approx 2^{-nD_{\mathrm{bits}}(P^*\Vert Q)}$, while in natural logarithms $Q^n(E)\approx e^{-nD_{\mathrm{nats}}(P^*\Vert Q)}$ with $D_{\mathrm{nats}}=D_{\mathrm{bits}}\ln 2$. Direction matters: the divergence is $D(\text{empirical}\Vert\text{true})$, not $D(\text{true}\Vert\text{empirical})$, and these differ because KL divergence is asymmetric. Choosing the wrong order gives the wrong exponential rate.

## Worked example

Let the true source be Bernoulli with parameter $p=1/4$ and consider the empirical type $q=1/2$. In bits the Sanov rate is
$$D(q\Vert p)=\tfrac12\log_2\frac{1/2}{1/4}+\tfrac12\log_2\frac{1/2}{3/4}=\tfrac12(1)+\tfrac12\log_2\frac23.$$
Since $\log_2(2/3)=-0.584963$, this equals $0.5-0.292481=0.207519$ bits. For a sample of length $n=10$ the exponent is $10\cdot0.207519=2.07519$ bits. As an exact boundary check, the event that all 10 draws are ones has empirical distribution $q=1$ and rate $D(1\Vert1/4)=\log_2 4=2$ bits, giving exponent 20 bits and exact probability $(1/4)^{10}=2^{-20}$.

## Counterexample

Swapping the arguments in Sanov's rate gives a different number. For true $p=1/4$ and empirical $q=1/2$ we found $D(q\Vert p)=0.207519$ bits. Reversing them gives
$$D(p\Vert q)=\tfrac14\log_2\tfrac12+\tfrac34\log_2\tfrac32=-0.25+0.438722=0.188722\text{ bits}.$$
The two exponents differ, so using $D(p\Vert q)$ when $q$ is the empirical distribution produces an incorrect large-deviation rate. The empirical law is always the first argument and the true law the second.

### Common mistake

A common mistake is to think of Sanov's theorem as giving an exact probability $2^{-nD(q\Vert p)}$ for every type rather than an exponential rate with a polynomial correction from type-class counting. Another error is to use cyclic symmetry of KL divergence or to forget the base conversion between bits and nats. The theorem also requires the true law to be positive on the alphabet so that no empirical type can have infinite divergence.

## Related concepts

This lesson builds on method of types and KL divergence and connects to large deviations, Cramér's theorem and universal source coding redundancy.
