# Shannon's noiseless source coding theorem

Shannon's noiseless source coding theorem identifies entropy as the exact asymptotic cost of lossless compression. Single-symbol codes pay at most one extra bit while block codes reduce that overhead per symbol to zero.

## Shannon's noiseless source coding theorem

Let $X$ be a discrete source with finite entropy $H(X)$ bits per symbol. For any uniquely decodable binary code the expected length satisfies $L\ge H(X)$ by McMillan's inequality and Gibbs' inequality. Conversely there exists a binary prefix code with expected length $L<H(X)+1$. Blocking $n$ iid symbols gives an expected length per symbol satisfying
$$H(X)\le \frac{L_n}{n}<H(X)+\frac1n,$$
so the infimum of achievable rates is $H(X)$ bits per symbol.

## Block coding and rate bounds

To prove achievability assign the $i$-th symbol of the length-$n$ block the Shannon length $l_i=\lceil\log_2(1/p_i)\rceil$. Then $l_i<\log_2(1/p_i)+1$, so taking expectation gives $L_n<H(X^n)+1=nH(X)+1$ for iid blocks. The Kraft sum satisfies $\sum_i 2^{-l_i}\le \sum_i p_i=1$, so the lengths are realizable by a prefix code. Dividing by $n$ yields the per-symbol bound. The converse follows because every block code is a uniquely decodable code on the block alphabet and McMillan applies.

## Ideal codeword lengths and achievability

Ideal lengths are $l_i^*=\log_2(1/p_i)$ and they satisfy Kraft equality exactly when all probabilities are powers of $1/2$. For general probabilities rounding up introduces at most one bit per symbol, which becomes negligible in long blocks. Non-dyadic probabilities such as $p=(1/3,1/3,1/3)$ require average code length greater than $\log_2 3$ in a single symbol but the gap vanishes per symbol as block length grows because arithmetic coding approaches the ideal length on blocks.

## Worked example

Let a source have probabilities $(1/3,1/3,1/3)$. Its entropy is $H=\log_2 3=1.584963$ bits. The Shannon lengths are $l_i=\lceil\log_2 3\rceil=2$ for every symbol, so the single-symbol code has expected length $L=2$ bits. The gap $L-H=0.415037$ bit is below one bit as the theorem guarantees and is strictly positive because the probabilities are not powers of $1/2$. For a block of $n=4$ iid symbols the per-symbol upper bound is $H+1/4=1.834963$ bits, and for a dyadic source with $H=1.5$ bits the lengths $(1,2,2)$ achieve $L=H=1.5$ bits already at block length one.

## Counterexample

The theorem does not promise that a single-symbol prefix code achieves $L=H$ for every source. For the three equiprobable symbols above every binary prefix code has expected length at least $5/3=1.666667$ bits and the Shannon code gives 2 bits, both strictly above $\log_2 3=1.584963$ bits. The gap closes only as block length tends to infinity or when probabilities are dyadic.

### Common mistake

Students often confuse the entropy lower bound with an achievable single-symbol length and claim that flat 2-bit coding is optimal for three symbols, or claim that Shannon coding always produces a Huffman code. Shannon lengths are a constructive achievability tool with $L<H+1$, whereas Huffman coding gives the exact optimum for a fixed source and block length one.

## Related concepts

This lesson builds on Kraft and McMillan and connects to Huffman coding, Shannon-Fano-Elias coding and AEP block arguments.
