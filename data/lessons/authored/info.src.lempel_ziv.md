# Dictionary parsing and Lempel-Ziv compression

Lempel-Ziv coding parses a source string into phrases and stores each phrase by referring to an earlier phrase plus one new symbol. It is a universal scheme that adapts to the empirical structure of the input without knowing the source distribution in advance.

## Dictionary parsing and LZ78 phrases

LZ78 builds a dictionary containing the empty phrase. Scanning left to right, it extends the current phrase until adding the next symbol produces a string not yet in the dictionary. That new string becomes a dictionary entry and a phrase, encoded as the pointer to its prefix and the new symbol. Parsing then restarts after that symbol. Each phrase is new and the dictionary grows by one entry per phrase, so after $m$ phrases there are $m+1$ entries including the empty phrase.

## Compression bounds for universal parsing

The number of phrases $c(s)$ in a string of length $n$ over an alphabet of size $k$ satisfies $c(s)\le n/(1-\epsilon)\log_k n$ for large $n$ and suitable small $\epsilon$ by a phrase-counting argument: if there are $c$ phrases their total length is at most the sum of the lengths needed to distinguish them in the dictionary. For a stationary ergodic source the compressed length per symbol converges to the entropy rate $H(\mathcal X)$ because the dictionary eventually contains essentially all high-probability phrases. The convergence is slow but requires no model of the source.

## Dictionary capacity and pointer coding

The number of distinct nonempty binary strings of length at most $L$ is
$$\sum_{m=1}^{L}2^m=2^{L+1}-2.$$
If the dictionary currently holds $D$ phrases, a pointer must select among $D+1$ options including the empty phrase, requiring $\lceil\log_2(D+1)\rceil$ bits. Each phrase also transmits the new symbol using $\lceil\log_2 k\rceil$ bits for a $k$-ary alphabet. Thus phrase cost grows logarithmically with dictionary size while each phrase covers an increasing number of source symbols.

## Derivation

LZ78 adds one new dictionary entry per phrase, so after $c$ phrases the dictionary has $c+1$ entries including the empty phrase. Distinguishing $c$ phrases whose total length is $n$ through their dictionary prefixes gives the phrase-count bound $c(s)\le n/(1-\epsilon)\log_k n$ for large $n$. The number of distinct nonempty binary strings of length at most $L$ is
$$\sum_{m=1}^L 2^m=2^{L+1}-2,$$
so a pointer into $D+1$ dictionary options costs $\lceil\log_2(D+1)\rceil$ bits, and the new symbol costs $\lceil\log_2 k\rceil$ bits over a $k$-ary alphabet.

## Worked example

Parse the binary string 010011 with LZ78. Reading left to right, the first new phrase is 0, then 1, then 00 because 0 is in the dictionary and 00 is new, then 11 because 1 is known and 11 is new. The parsing produces four phrases and the dictionary after parsing has five entries including the empty string. A dictionary of $D=10$ phrases requires $\lceil\log_2 11\rceil=4$ pointer bits. A complete binary dictionary containing all nonempty strings of length at most 4 has $2^5-2=30$ entries.

## Counterexample

Lempel-Ziv compression can expand very short strings. The string 01 parses into two phrases of length one, and each LZ78 phrase requires a pointer plus a symbol bit, so the encoded representation uses more than the two raw bits of the input. Optimality is asymptotic over long strings and valid sources; it does not guarantee that every individual short message shrinks.

### Common mistake

A common mistake is to omit the empty phrase when computing pointer width, using $\lceil\log_2 D\rceil$ instead of $\lceil\log_2(D+1)\rceil$. Another error is to believe that LZ78 needs the source distribution or that its phrases are all single symbols; phrases reuse earlier dictionary entries and grow over time.

## Related concepts

This lesson builds on entropy rate and arithmetic coding and leads to universal source coding and minimax redundancy.
