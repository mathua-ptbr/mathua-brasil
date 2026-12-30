# Shannon-Fano-Elias and arithmetic coding

Shannon-Fano-Elias coding converts cumulative probabilities into binary intervals and selects a point near each interval midpoint. Arithmetic coding extends the same interval idea from one symbol to entire blocks, achieving entropy per symbol in the limit.

## Interval assignment and cumulative probabilities

Order the source symbols so that each has probability $p(x)>0$ and define the cumulative distribution $F(x)=\sum_{y<x}p(y)$ and the midpoint $\bar F(x)=F(x)+p(x)/2$. The interval $[F(x),F(x)+p(x))$ partitions $[0,1)$. The midpoint lies strictly inside its interval and its binary expansion encodes the symbol. The intervals of different symbols are disjoint and cover the unit interval.

## Shannon-Fano-Elias codeword lengths

The SFE codeword for symbol $x$ is the binary expansion of $\bar F(x)$ truncated to
$$l(x)=\left\lceil\log_2\frac1{p(x)}\right\rceil+1$$
bits. Adding the extra bit makes the represented dyadic interval of length $2^{-l(x)}$ fit inside the symbol interval because $2^{-l(x)}\le p(x)/2$. The resulting code is prefix-free and has expected length $L<H(X)+2$, since $l(x)<\log_2(1/p(x))+2$ and taking expectation yields the bound. It is typically within two bits of entropy rather than one bit as in Huffman coding.

## Arithmetic coding as the block length limit

Arithmetic coding applies interval subdivision to a whole sequence. Each new symbol maps the current interval to a subinterval proportional to its probability. After $n$ symbols the final interval has length $\prod_{i=1}^n p(x_i)$ and any point inside identifies the sequence with about $\sum_i\log_2(1/p(x_i))$ bits. For an ergodic source the average length per symbol tends to the entropy rate $H(\mathcal X)$, so the constant overhead of single-symbol SFE disappears per symbol in the block limit.

## Derivation

Order the symbols and set $F(x)=\sum_{y<x}p(y)$ and $\bar F(x)=F(x)+p(x)/2$. The midpoint lies inside the interval $[F(x),F(x)+p(x))$. Truncating the binary expansion of $\bar F(x)$ to
$$l(x)=\left\lceil\log_2\frac1{p(x)}\right\rceil+1$$
bits represents a dyadic interval of length $2^{-l(x)}\le p(x)/2$ around the midpoint, which lies inside the symbol interval. Hence different codewords cannot be prefixes. Since $l(x)<\log_2(1/p(x))+2$, averaging gives $L<H(X)+2$.

## Worked example

Take the ordered source with probabilities $(1/4,1/4,1/2)$ on symbols $a,b,c$. The cumulative probabilities are $F(a)=0$, $F(b)=1/4$ and $F(c)=1/2$. The midpoints are $\bar F(a)=1/8$, $\bar F(b)=1/4+1/8=3/8$ and $\bar F(c)=1/2+1/4=3/4$. Their SFE lengths are $\lceil\log_2 4\rceil+1=3$ for $a$, 3 for $b$ and $\lceil\log_2 2\rceil+1=2$ for $c$. Truncating the binary expansions gives codewords 001, 011 and 11, whose Kraft sum is $1/8+1/8+1/4=1/2$. The expected length is $\tfrac14\cdot3+\tfrac14\cdot3+\tfrac12\cdot2=2.5$ bits while $H=1.5$ bits, so the SFE penalty exceeds one bit and remains below the upper bound $H+2=3.5$ bits.

## Counterexample

The SFE bound $L<H+2$ cannot be improved to $L<H+1$ in general. For the uniform ternary source $p=(1/3,1/3,1/3)$ the entropy is $\log_2 3=1.584963$ bits, while every SFE length is $\lceil\log_2 3\rceil+1=3$ bits, so $L=3>H+1=2.584963$. Huffman coding improves this source to average length $5/3$ bits.

### Common mistake

A common mistake is to truncate $\bar F(x)$ to $\lceil\log_2(1/p(x))\rceil$ bits and drop the extra guard bit, which can cause overlapping binary intervals at dyadic boundaries. Another error is to confuse SFE with arithmetic coding and claim that SFE attains entropy exactly for single symbols; arithmetic coding attains entropy only in the block limit.

## Related concepts

This lesson builds on Shannon source coding and prepares dictionary compression, arithmetic coding practice and universal coding.
