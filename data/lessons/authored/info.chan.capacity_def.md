# Information channel capacity optimization

The capacity of a channel is the maximum mutual information that can be transferred per use, optimized over all input distributions. It is a single number attached to the channel that governs the asymptotic rate of reliable communication.

## Capacity as a supremum of mutual information

For a discrete memoryless channel $W(y\mid x)$ the information capacity in bits per use is
$$C=\max_{p_X} I(X;Y)=\max_{p_X}\sum_{x,y}p_X(x)W(y\mid x)\log_2\frac{W(y\mid x)}{r(y)},$$
where $r(y)=\sum_x p_X(x)W(y\mid x)$. The maximum is over probability distributions $p_X$ on the finite input alphabet. For every fixed $p_X$ the value $I(X;Y)$ is computed from the induced output marginal and the conditional law $W$. Capacity depends only on the channel matrix and not on the prior data.

## Optimization over input distributions

The functional $p_X\mapsto I(p_X,W)$ is concave in $p_X$ because mutual information is concave in the input distribution for a fixed channel. Since the simplex of input distributions is compact and the functional continuous, the maximum exists and can be found by concave optimization. Standard upper bounds are $C\le\log_2|\mathcal X|$ and $C\le\log_2|\mathcal Y|$, because $I(X;Y)\le H(X)\le\log_2|\mathcal X|$ and $I(X;Y)\le H(Y)\le\log_2|\mathcal Y|$. Weakly symmetric channels have a closed-form optimum with uniform input.

## Upper bounds and operational interpretation

Operationally, a block code of rate $R=(\log_2 M)/n$ bits per use is achievable when $R<C$: for every $\epsilon>0$ there exists for large $n$ a code with $M\ge 2^{n(C-\epsilon)}$ messages and block error probability at most $\epsilon$. Conversely if $R>C$ the error probability cannot tend to zero. Capacity therefore separates rates at which reliable communication is possible from rates at which it is impossible, without specifying the code construction.

## Theorem

For a discrete memoryless channel $W(y\mid x)$, the information capacity $C=\max_{p_X}I(X;Y)$ equals the supremum of rates $R=(\log_2 M)/n$ for which block codes exist with vanishing error probability. Rates below $C$ are achievable by random coding and rates above $C$ are excluded by the Fano converse. Mutual information is concave in $p_X$ and the simplex is compact, so the maximum exists, and $I(X;Y)\le H(X)\le\log_2|\mathcal X|$ together with $I(X;Y)\le H(Y)\le\log_2|\mathcal Y|$ gives the two elementary upper bounds.

## Worked example

Consider the binary channel $W(1\mid 0)=1/8$ and $W(1\mid 1)=3/4$ with uniform input. The output one-probability is
$$r(1)=\tfrac12\cdot\tfrac18+\tfrac12\cdot\tfrac34=\tfrac1{16}+\tfrac{6}{16}=\tfrac{7}{16}.$$
The output entropy is $H(Y)=h_2(7/16)=0.988699$ bits. The conditional output entropy is $H(Y\mid X)=\tfrac12 h_2(1/8)+\tfrac12 h_2(3/4)=0.5(0.543564+0.811278)=0.677421$ bits. Hence at uniform input $I(X;Y)=0.988699-0.677421=0.311278$ bits. This is a lower bound on the capacity, which equals 0.311278 bits if optimization confirms uniform input is optimal for this channel.

## Counterexample

Capacity is not the mutual information at an arbitrary input distribution. For a BSC with crossover $1/4$ the capacity is $1-h_2(1/4)=0.188722$ bits, attained by uniform input. If the input is skewed with $p(1)=0.9$ then the output is skewed too and direct computation gives $I\approx 0.070013$ bits, much smaller than the capacity. Maximizing requires searching over input distributions rather than fixing one convenient choice.

### Common mistake

A frequent error is to maximize $H(Y)$ alone while ignoring $H(Y\mid X)$, or to assume uniform input is always optimal. Another misconception is that capacity depends on the source distribution; it is a property of the channel transition law alone while the actual rate for a given input distribution is the mutual information $I(p_X,W)$.

## Related concepts

This lesson builds on DMC transition matrices and BSC/BEC examples and leads to symmetric channels, coding achievability and the coding converse.
