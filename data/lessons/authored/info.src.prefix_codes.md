# Uniquely decodable and prefix-free codes

A code assigns a binary or D-ary string to each source symbol. Prefix-free codes forbid one codeword from being a prefix of another so decoding is instantaneous, while uniquely decodable codes only require unique parsing of every concatenation.

## Prefix-free and uniquely decodable codes

Let $\mathcal C=\{c_1,\dots,c_M\}$ be codewords over an alphabet of size $D$. The code is uniquely decodable if every finite concatenation of codewords has at most one factorization into codewords. It is prefix-free, also called instantaneous, if no codeword $c_i$ is a prefix of a different codeword $c_j$. Every prefix-free code is uniquely decodable because a decoder reads bits until it completes the first codeword and then restarts. The converse fails: the binary code $\{0,01\}$ is uniquely decodable but not prefix-free.

## Tree representation and Kraft inequality

A binary prefix code corresponds to leaves of a rooted binary tree where edge labels are 0 and 1. A codeword of length $l$ occupies a subtree fraction $2^{-l}$ of the unit interval, so the subintervals of a prefix code are disjoint and
$$\sum_i 2^{-l_i}\le 1.$$
The same inequality with $D^{-l_i}$ holds for a $D$-ary alphabet. Conversely any finite set of positive integers satisfying $\sum_i 2^{-l_i}\le 1$ can be realized as a binary prefix code by assigning leaves in order of increasing length. The sum equals one exactly for a complete prefix code.

## Decoding and extension counts

A fixed prefix of length $l$ leaves $n-l$ free bits in a string of length $n$, so exactly $2^{n-l}$ length-$n$ strings extend that prefix. Prefix-free condition means the sets of extensions of different codewords are disjoint at every sufficiently large length $n$. This counting argument proves the Kraft inequality by observing that the total number of length-$n$ extensions of all $M$ codewords is $\sum_i 2^{n-l_i}\le 2^n$ for any $n$ at least the maximum length.

## Derivation

A codeword of length $l_i$ fixes the first $l_i$ bits, so it rules out $2^{n-l_i}$ length-$n$ extensions for every $n$ at least the maximum codeword length. Prefix-freeness makes the extension sets of different codewords disjoint. Because all extensions lie among the $2^n$ binary strings,
$$\sum_i 2^{n-l_i}\le 2^n\implies\sum_i 2^{-l_i}\le1.$$
Replacing 2 by $D$ gives the $D$-ary Kraft inequality, and assigning leaves in increasing length order shows any positive integers satisfying the inequality can be realized by a prefix code.

## Worked example

Let a binary prefix code have codeword lengths 2,2,3. Its Kraft sum is
$$2^{-2}+2^{-2}+2^{-3}=\tfrac14+\tfrac14+\tfrac18=\tfrac58\le 1.$$
Scaling by $2^3=8$ gives the integer sum $2+2+1=5$, which is at most 8. One possible code is $\{00,01,100\}$. The codeword of length 2 extends to $2^{5-2}=8$ binary strings of length 5, and the three codewords together extend to $8+8+4=20$ length-5 strings out of 32, leaving slack because the code is not complete. To complete it one could add codewords of lengths 3,3 or a length-3 and length-4 pair.

## Counterexample

The set $\{0,01\}$ is a counterexample to the claim that every uniquely decodable code is prefix-free. Both codewords start with 0 and a decoder parses a stream by taking 01 whenever the next bit is 1 and taking 0 only when the next bit begins another codeword. Thus parsing is unique, yet 0 is a prefix of 01. Applying the tree criterion directly to this code would miss the distinction between instantaneous and merely unique decodability.

### Common mistake

A common mistake is to check only that no codeword equals another shorter prefix for the specific examples one remembers, rather than checking all pairs. Another error is to assume Kraft equality is required for a prefix code; inequality suffices and complete codes are the special case where the sum is one.

## Related concepts

This lesson builds on trees and typical sequences and leads to the Kraft-McMillan inequality, Huffman coding and arithmetic coding.
