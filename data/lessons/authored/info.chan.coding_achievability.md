# Shannon's noisy-channel coding achievability

Shannon's noisy-channel coding theorem shows that every rate below capacity is achievable with vanishing block error probability. The proof uses random codebooks and jointly typical decoding, turning the packing lemma into an explicit existence statement.

## Achievability and random coding

For a discrete memoryless channel with capacity $C$ every rate $R<C$ is achievable: for any $\epsilon>0$ there is a sequence of block codes with $2^{nR}$ messages and average error probability tending to zero as $n\to\infty$. The random-coding proof does not construct a deterministic code directly. Instead it draws $M=2^{nR}$ codewords independently from a capacity-achieving input distribution, shows that the average error probability over random codebooks tends to zero, and deduces that at least one deterministic codebook also has small error.

## Rate, block length and message count

A block code of block length $n$ and $M$ messages has rate
$$R=\frac{\log_2 M}{n}\text{ bits per channel use}.$$
For a target rate $R$ and message exponent $k=\log_2 M$ the minimum block length in whole uses is $n=\lceil k/R\rceil$. Conversely a block of length $n$ at rate $R$ can carry about $2^{nR}$ messages. The capacity theorem concerns rates in bits per channel use, so message counts and block lengths must be converted through this formula before comparing a code with $C$.

## Joint typical decoding and the union bound

The decoder observes $y^n$ and searches for a message $m$ such that $(x^n(m),y^n)$ is jointly typical. By the joint AEP the correct message passes the test with probability approaching one. An incorrect message passes with probability at most $2^{-n(I(X;Y)-\epsilon)}$ for large $n$. A union bound over the $M-1$ wrong messages gives an error upper bound that vanishes when $M\le 2^{n(I(X;Y)-2\epsilon)}$. Choosing the input law near capacity proves that all rates below $C$ are achievable.

## Derivation

Draw $M=2^{nR}$ codewords independently from $p_X$. For the correct message, joint typicality fails with probability tending to zero. For each of the $M-1$ wrong messages, the probability of joint typicality with the received output is at most $2^{-n(I(X;Y)-\epsilon)}$ for large $n$. The union bound gives
$$P_e\le (M-1)2^{-n(I(X;Y)-\epsilon)}+o(1),$$
which tends to zero when $R<I(X;Y)$. Maximizing over input laws recovers every rate $R<C$.

## Worked example

Suppose a code carries $M=16$ messages in blocks of $n=8$ channel uses. Its rate is
$$R=\frac{\log_2 M}{n}=\frac{4}{8}=0.5\text{ bits per channel use}.$$
If the channel is a BSC with crossover $\epsilon=1/4$, capacity is $C=1-h_2(1/4)=0.188722$ bits per use, so $R=0.5>C$ is above capacity and no vanishing-error code exists at that rate. For a noiseless binary channel capacity is 1 bit per use, so $R=0.5<C$ is achievable. To send $k=6$ bits at rate $R=1.5$ bits per use the minimum block length is $n=\lceil 6/1.5\rceil=4$ uses.

## Counterexample

A random codebook does not work at rates above capacity. If one draws $M=2^{nR}$ codewords with $R>C$ and uses jointly typical decoding, the union bound bound $M\,2^{-n(I-\epsilon)}$ grows exponentially rather than shrinking, and the true error probability tends to one for memoryless channels. Randomness of the codebook cannot overcome the converse bound that limits every code at that rate.

### Common mistake

A common mistake is to report rate as $\log_2 M$ without dividing by block length $n$, or to demand zero error at finite $n$ from the achievability theorem. Achievability gives error probability below any prescribed positive threshold for sufficiently large $n$, while zero-error codes are a separate restrictive subclass. Another error is to confuse the message count exponent $nR$ with the number of uses $n$.

## Related concepts

This lesson builds on joint typicality and leads to the Fano converse, error exponents and source-channel separation.
