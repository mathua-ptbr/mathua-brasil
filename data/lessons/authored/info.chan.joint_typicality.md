# Jointly typical sequences and packing lemma

Joint typicality describes pairs of sequences whose empirical behavior matches a joint distribution. The packing lemma counts how many codewords can have disjoint typical decoding sets and proves the achievability step of channel coding.

## Jointly typical pairs

Let $(X,Y)$ have joint law $p(x,y)$ on finite alphabets and let $\epsilon>0$. The jointly typical set $A_\epsilon^{(n)}$ consists of pairs $(x^n,y^n)$ such that the joint self-information is within $n\epsilon$ of $nH(X,Y)$, and usually also each marginal sequence is typical for its marginal law. For iid pairs drawn from $p(x,y)$ the joint AEP gives
$$\Pr\bigl((X^n,Y^n)\in A_\epsilon^{(n)}\bigr)\to 1\quad\text{as }n\to\infty.$$
Every jointly typical pair has probability between $2^{-n(H(X,Y)+\epsilon)}$ and $2^{-n(H(X,Y)-\epsilon)}$.

## Size of the jointly typical set

Summing the probability lower bound over the jointly typical set and using total probability at most one yields
$$|A_\epsilon^{(n)}|\le 2^{n(H(X,Y)+\epsilon)}.$$
For a fixed typical $x^n$ the number of $y^n$ jointly typical with it is at most $2^{n(H(Y\mid X)+\epsilon)}$, because all such pairs share the same $x^n$ and the conditional probabilities are bounded by the joint typical window. This conditional count is the volume used in decoding: looking only within the conditional typical cloud for a received $y^n$ leaves only about $2^{n(H(Y\mid X)+\epsilon)}$ candidates among all typical inputs.

## The packing lemma and its consequences

Generate $M=2^{nR}$ codewords $X^n(m)$ independently from $p_X$. For a fixed message and output from the channel, the probability that an independent codeword is jointly typical with the output is bounded by $2^{-n(I(X;Y)-\epsilon)}$ for large $n$. A union bound over the other $M-1$ codewords gives
$$P_e\le (M-1)2^{-n(I(X;Y)-\epsilon)}+o(1),$$
which tends to zero whenever $R<I(X;Y)$. Maximizing over input distributions upgrades $I(X;Y)$ to capacity $C$ and proves achievability of every rate below capacity.

## Worked example

Take block length $n=4$, joint entropy $H(X,Y)=3/2$ bits and tolerance $\epsilon=1/2$. A jointly typical pair has probability between $2^{-4(2)}=2^{-8}=1/256$ and $2^{-4(1)}=2^{-4}=1/16$, so the jointly typical set has size at most $2^{4(2)}=2^8=256$. If mutual information is $I=1$ bit and we set tolerance $\epsilon=1/4$, the packing exponent is $n(I-\epsilon)=4\cdot 3/4=3$ bits, so packing supports about $2^3=8$ messages with error tending to zero in the ideal asymptotic accounting.

## Counterexample

The jointly typical set is not the Cartesian product of the marginal typical sets. Let $X$ and $Y$ both be $n$ fair bits with $Y=X$. Each marginal typical set has about $2^n$ strings, so their Cartesian product has $2^{2n}$ pairs. But the jointly typical set for $p(x,y)$ with $Y=X$ contains only the $2^n$ diagonal pairs, smaller by a factor $2^n$. Ignoring correlation and multiplying marginal volumes overcounts candidate decodings exponentially.

### Common mistake

A common mistake is to bound the number of codewords by $2^{nH(Y)}$ or $2^{nH(X,Y)}$ instead of the mutual-information exponent $2^{nI(X;Y)}$. Another error is to omit the tolerance $\epsilon$ or to treat joint typicality as a deterministic constraint on every sequence rather than a high-probability event for the random pair.

## Related concepts

This lesson builds on typical sets and leads to coding achievability, the packing lemma and error exponents.
