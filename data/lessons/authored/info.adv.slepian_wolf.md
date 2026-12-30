# Distributed source coding and Slepian-Wolf theorem

Slepian-Wolf coding compresses correlated sources that are encoded separately and decoded jointly. Its central result is that separate encoders can achieve the same total rate as if they had joint access to both sources.

## Distributed source coding setup

Let $(X_i,Y_i)$ be i.i.d. pairs drawn from a joint distribution $p(x,y)$ on finite alphabets. Encoder 1 observes only the sequence $X^n$ and sends an index at rate $R_1$ bits per source symbol to a decoder. Encoder 2 observes only $Y^n$ and sends an index at rate $R_2$. The decoder sees both indices and must reconstruct $(X^n,Y^n)$ with vanishing error probability. Neither encoder knows the other source sequence, so the codewords for $X^n$ cannot depend on $Y^n$ although the encoder may know the joint statistics $p(x,y)$.

## Slepian-Wolf rate region

The Slepian-Wolf theorem states that the achievable rate region for vanishing block error is the set of pairs $(R_1,R_2)$ satisfying
$$R_1\ge H(X\mid Y),\qquad R_2\ge H(Y\mid X),\qquad R_1+R_2\ge H(X,Y).$$
Because $H(X,Y)=H(X)+H(Y\mid X)=H(Y)+H(X\mid Y)$, the region is an unbounded pentagon with two corner points $(H(X\mid Y),H(Y))$ and $(H(X),H(Y\mid X))$. The sum-rate constraint is the joint entropy, so distributed separate encoding does not pay an extra sum-rate penalty relative to joint encoding. The corners hit the individual conditional entropy bounds.

## Achievability by random binning and corner points

Achievability uses random binning. Assign every typical $x^n$ uniformly at random to one of $2^{nR_1}$ bins and every typical $y^n$ to one of $2^{nR_2}$ bins. The decoder searches for a pair in the received bins that is jointly typical at the chosen type. The method-of-types packing count shows that the probability of a false jointly typical pair vanishes when the three inequalities hold. At the corner $(H(X\mid Y),H(Y))$ encoder 2 sends its full compressed description and encoder 1 sends a bin index at conditional rate $H(X\mid Y)$ that resolves $X^n$ once $Y^n$ is known at the decoder.

## Theorem

For iid pairs $(X_i,Y_i)$ encoded separately and decoded jointly, the achievable rate region for vanishing block error is
$$R_1\ge H(X\mid Y),\qquad R_2\ge H(Y\mid X),\qquad R_1+R_2\ge H(X,Y).$$
Achievability follows from random binning: each typical $x^n$ and $y^n$ is assigned to a bin of size $2^{nR_1}$ or $2^{nR_2}$, and the probability that the received bins contain a false jointly typical pair vanishes when the three inequalities hold. The converse applies Fano's inequality and the chain rule to the two bin indices.

## Worked example

Let two correlated sources have $H(X)=3$ bits, $H(Y)=3$ bits and $I(X;Y)=1$ bit per symbol. Then the joint entropy is
$$H(X,Y)=H(X)+H(Y)-I(X;Y)=3+3-1=5\text{ bits per symbol pair}.$$
The conditional entropies are $H(X\mid Y)=3-1=2$ bits and $H(Y\mid X)=3-1=2$ bits. The Slepian-Wolf constraints are therefore $R_1\ge 2$, $R_2\ge 2$ and $R_1+R_2\ge 5$. The symmetric operating point $(2.5,2.5)$ is achievable by time sharing between the corners $(2,3)$ and $(3,2)$, and the minimum total rate is 5 bits per symbol pair. Separate marginal compression would spend $3+3=6$ bits and waste the one bit of mutual information.

## Counterexample

The corner conditions cannot be relaxed by making the other encoder more generous. If $R_2=3=H(Y)$ is enough to reconstruct $Y$ without side information, one might guess $R_1$ could fall below $H(X\mid Y)=2$ because the decoder has plenty of bits from encoder 2. But if $R_1=1$ and $R_2=3$, then the sum $R_1+R_2=4$ is below $H(X,Y)=5$ and $R_1$ is below $H(X\mid Y)=2$, so by the converse many $X^n$ sequences consistent with $Y^n$ fall into the same bin and decoding fails with high probability. Extra rate for one source cannot substitute for the conditional entropy requirement on the other below the region boundary.

### Common mistake

A common mistake is to think distributed coding must pay an extra sum-rate cost compared with joint encoding, or that the encoders need to communicate with each other before sending their bin indices. Another error is to use only the sum-rate bound $R_1+R_2\ge H(X,Y)$ and ignore the conditional bounds $R_1\ge H(X\mid Y)$ and $R_2\ge H(Y\mid X)$, which cut off the lower corners of the achievable region.

## Related concepts

This lesson builds on mutual information and chain rules and connects to multiple-access channel capacity via binning duality.
