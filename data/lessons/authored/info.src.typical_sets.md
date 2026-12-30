# Typical sets and volume bounds

Typical sets turn the asymptotic equipartition property into explicit probability and counting inequalities. They are the main tool for proving source coding achievability and for bounding the number of distinguishable messages in channel coding.

## Typical set definition and probability bounds

For $\epsilon>0$ and block length $n$ define the typical set
$$A_\epsilon^{(n)}=\left\{x^n:\left|-\frac1n\log_2 p(x^n)-H(X)\right|\le\epsilon\right\}.$$
Membership is equivalent to the two-sided probability bound
$$2^{-n(H+\epsilon)}\le p(x^n)\le 2^{-n(H-\epsilon)}.$$
By the weak law of large numbers $\Pr(A_\epsilon^{(n)})\to 1$ as $n\to\infty$ for an iid source. For finite $n$ the probability guarantee requires $n$ large enough that the sample average concentrates within $\epsilon$.

## Size and volume bounds

Multiplying the lower probability bound by the number of typical sequences and summing gives
$$(1-\epsilon)2^{n(H-\epsilon)}\le |A_\epsilon^{(n)}|\le 2^{n(H+\epsilon)}$$
for sufficiently large $n$ when $\Pr(A_\epsilon^{(n)})\ge 1-\epsilon$. The upper bound follows because the total probability of the set is at most one and each member has probability at least $2^{-n(H+\epsilon)}$. The fraction of all length-$n$ strings that is typical decays like $2^{-n(\log_2|\mathcal X|-H)}$ whenever $H<\log_2|\mathcal X|$.

## Union bound and applications

Typical-set arguments combine a counting bound with a union bound over good codewords. If each message maps to a typical sequence and there are at most $2^{n(H+\epsilon)}$ distinct typical sequences, then at most that many messages can be represented with zero error at block exponent $H$. In channel coding the same volume calculation, applied to jointly typical pairs, gives the packing lemma and the achievability half of Shannon's noisy-channel theorem.

## Derivation

Membership in $A_\epsilon^{(n)}$ is equivalent to $|-(1/n)\log_2 p(x^n)-H(X)|\le\epsilon$, which gives $2^{-n(H+\epsilon)}\le p(x^n)\le2^{-n(H-\epsilon)}$. Summing the lower bound over the typical set and using $\Pr(A_\epsilon^{(n)})\ge1-\epsilon$ yields the upper bound $|A_\epsilon^{(n)}|\le2^{n(H+\epsilon)}$. Summing the upper bound and using $\Pr(A_\epsilon^{(n)})\le1$ yields the lower bound $|A_\epsilon^{(n)}|\ge(1-\epsilon)2^{n(H-\epsilon)}$. Dividing by $2^n$ gives the typical fraction $2^{-n(\log_2|\mathcal X|-H)}$.

## Worked example

Take an iid source with entropy $H=3/2$ bits, block length $n=4$ and tolerance $\epsilon=1/2$ bit. Every typical sequence then satisfies
$$2^{-4(3/2+1/2)}\le p(x^4)\le 2^{-4(3/2-1/2)},$$
that is $2^{-8}\le p(x^4)\le 2^{-4}$, or between $1/256$ and $1/16$. The size upper bound is $|A_{1/2}^{(4)}|\le 2^8=256$. If the probability of the typical set is at least $1-\epsilon=1/2$, the lower size bound is $|A_{1/2}^{(4)}|\ge (1/2)2^{4}=8$. Thus the typical set contains between 8 and 256 sequences for these parameters.

## Counterexample

The typical set can be empty for small $n$ when $\epsilon=0$ and the probabilities are not exact powers of $1/2$. For example let $X$ be uniform on three symbols so $H=\log_2 3$ and let $n=1$. No single outcome has $p(x)=1/3=2^{-H}$ because $1/3$ is not a power of two, so $A_0^{(1)}=\varnothing$ even though the source has positive entropy. The asymptotic theorem requires $n$ large and typically $\epsilon>0$.

### Common mistake

A common mistake is to treat $|A_\epsilon^{(n)}|=2^{nH}$ as an exact identity and forget the exponential tolerance factors $2^{\pm n\epsilon}$. Another error is to call a sequence typical merely because it is likely; typicality is a statement about individual normalized self-information, not about ranking outcomes by probability.

## Related concepts

This lesson builds on the asymptotic equipartition property and supports the method of types, joint typicality and channel coding theorems.
