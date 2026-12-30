# Kraft and McMillan codeword-length inequalities

The Kraft inequality characterizes which codeword lengths can belong to a prefix code, and McMillan's theorem extends the same inequality to every uniquely decodable code. Combined with Gibbs' inequality it yields the entropy lower bound on expected codeword length.

## Kraft inequality for prefix codes

For a prefix-free code over a $D$-ary alphabet with codeword lengths $l_1,\dots,l_M$ the Kraft sum satisfies
$$K=\sum_{i=1}^M D^{-l_i}\le 1.$$
Conversely, given positive integers $l_i$ with $K\le 1$ one can build a $D$-ary prefix code with those lengths by ordering the lengths and assigning each codeword the next available leaf of a $D$-ary tree. The condition is therefore necessary and sufficient for the existence of a prefix code with the prescribed lengths. Complete prefix codes are those with $K=1$.

## McMillan extension to uniquely decodable codes

McMillan's inequality states that every uniquely decodable $D$-ary code also satisfies $\sum_i D^{-l_i}\le 1$. One proof raises the sum to the $N$-th power and observes that it counts weighted concatenations of $N$ codewords by total length. Unique decodability bounds the number of distinct concatenations of total length $m$ by $D^m$, and comparing the largest length growth for $N\to\infty$ forces $K\le 1$. Thus the Kraft condition does not depend on instantaneous decoding.

## Expected length and the entropy lower bound

Let a source have probabilities $p_i$ and entropy $H_D(p)=-\sum_i p_i\log_D p_i$, and let a uniquely decodable $D$-ary code have lengths $l_i$. Define the sub-probability $q_i=D^{-l_i}/K$ where $K=\sum_i D^{-l_i}\le 1$. Gibbs' inequality gives
$$D(p\Vert q)=\sum_i p_i\log_D\frac{p_i}{q_i}\ge 0,$$
which rearranges to $L=\sum_i p_i l_i\ge H_D(p)$ because $\ln K\le 0$. Equality requires $l_i=-\log_D p_i$ and $K=1$, so exact equality needs probabilities that are powers of $1/D$.

## Theorem

A prefix code over a $D$-ary alphabet with codeword lengths $l_1,\dots,l_M$ exists if and only if $\sum_i D^{-l_i}\le1$, and every uniquely decodable $D$-ary code satisfies the same inequality (McMillan). For prefix codes the subtree fraction $D^{-l_i}$ of each leaf is disjoint inside the root of mass one, so the sum is at most one. For unique decodability raise $K=\sum_i D^{-l_i}$ to the $N$-th power, count concatenations of total length $m$ bounded by $D^m$, and let $N\to\infty$ to force $K\le1$.

## Worked example

Consider a ternary code with codeword lengths 1,2,2. The Kraft sum is
$$3^{-1}+3^{-2}+3^{-2}=\tfrac13+\tfrac19+\tfrac19=\tfrac59\le 1.$$
Multiplying by $3^2=9$ gives the scaled integer sum $3+1+1=5\le 9$, so such a prefix code exists; one example is $\{0,10,11\}$. For the binary source with probabilities $(1/2,1/4,1/4)$ and Huffman lengths $(1,2,2)$ the Kraft sum is $1/2+1/4+1/4=1$ and the expected length is $L=1\cdot 1/2+2\cdot 1/4+2\cdot 1/4=1.5$ bits. The entropy is $H=1.5$ bits, so the lower bound is attained with equality because every probability is a power of $1/2$.

## Counterexample

The binary lengths $(1,1,3)$ give Kraft sum $1/2+1/2+1/8=9/8>1$, so no prefix code with those lengths exists. Attempting to place two length-one codewords already uses both 0 and 1, leaving no string of any positive length free for the third codeword. This refutes the idea that adding enough longer codewords can compensate for too many short ones.

### Common mistake

A common mistake is to believe that Kraft equality must hold for every prefix code, when in fact any sum at most one is valid. Another error is to apply the expected-length lower bound to non-uniquely-decodable codes, which can violate McMillan's inequality and beat entropy on some distributions.

## Related concepts

This lesson follows prefix-free codes and prepares Shannon's source coding theorem, Huffman optimality and Shannon-Fano-Elias coding.
