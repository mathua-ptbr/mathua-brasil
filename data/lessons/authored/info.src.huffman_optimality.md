# Optimality and redundancy of Huffman coding

Huffman coding builds a binary prefix tree by repeatedly merging the two least probable symbols. The resulting code minimizes expected codeword length among all binary prefix codes and its redundancy above entropy is always nonnegative and less than one bit.

## Huffman algorithm and tree construction

Given source probabilities $p_1,\dots,p_M$ with $M\ge 2$ create a leaf for each symbol. Repeatedly remove the two nodes of smallest weight, create a parent whose weight is their sum and insert it, until one root remains. Reading the path from root to each leaf gives the codeword. The weighted path length equals the sum of all internal node weights, which also equals the sum of the merge weights. Ties in the two smallest weights can produce different trees but the same optimal cost.

## Optimality proof by exchange argument

Huffman optimality follows by induction on the number of symbols. In any optimal binary prefix tree the two least probable symbols can be placed at maximum depth as siblings: swapping a deeper symbol with a shallower one cannot increase weighted path length, and the two deepest leaves can be taken as a sibling pair without increasing cost. Contracting that sibling pair into one pseudo-symbol with probability $p_a+p_b$ reduces the problem to one with $M-1$ symbols, whose optimal cost plus $p_a+p_b$ equals the optimal cost of the original tree. The Huffman merge performs exactly this contraction.

## Redundancy bounds and non-dyadic sources

Let $L_H$ be the Huffman expected length and $H$ the source entropy. Combining Shannon's bound with optimality gives
$$0\le L_H-H<1.$$
The lower bound comes from McMillan and Gibbs, and the strict upper bound comes from the Shannon code, which Huffman can only improve upon. Equality $L_H=H$ holds when the optimal lengths equal $-\log_2 p_i$, in particular when all probabilities are powers of $1/2$ with a complete tree. For $M$ equiprobable symbols the redundancy approaches zero as $M$ grows through powers of two.

## Theorem

Among all binary prefix codes for probabilities $p_1,\dots,p_M$, Huffman coding minimizes the expected codeword length $L$. In any optimal tree the two least probable symbols can be placed at maximum depth as siblings by an exchange argument that cannot increase weighted path length, and contracting that sibling pair gives a tree on $M-1$ symbols with pseudo-symbol probability $p_a+p_b$. Induction on $M$ matches the contraction to the Huffman merge. Combining optimality with the Shannon code bound gives $0\le L_H-H<1$.

## Worked example

Take probabilities $(0.4,0.2,0.2,0.2)$. Merge the two smallest weights $0.2+0.2=0.4$, then merge $0.2+0.4=0.6$, then merge $0.4+0.6=1$. The sum of merge weights is $0.4+0.6+1=2$, which is the weighted path length, so $L_H=2$ bits. The entropy is
$$H=-0.4\log_2 0.4-3(0.2\log_2 0.2)=0.528771+1.393157=1.921928\text{ bits}.$$
Hence the redundancy is $L_H-H=0.078072$ bits, which lies between zero and one. One resulting code has lengths 1 for the first symbol and 2,3,3 for the others, giving $0.4\cdot 1+0.2\cdot 2+0.2\cdot 3+0.2\cdot 3=2$ bits.

## Counterexample

For three equiprobable symbols, optimal binary codeword lengths are $(1,2,2)$ with expected length $5/3=1.666667$ bits, while all-equal length-two codes give 2 bits. The equal-probability source therefore has no optimal code with equal lengths because a binary tree cannot have exactly three leaves at the same depth. Choosing the equal-length code is suboptimal and refutes the intuition that equal probabilities should always receive equal lengths.

### Common mistake

A common mistake is to merge the two most probable symbols first, which produces a valid prefix tree whose expected length exceeds the optimal value. Another error is to stop the merges when only two probabilities remain and forget the final root merge that determines the top bit, causing either invalid Kraft sums or wrong expected lengths.

## Related concepts

This lesson builds on prefix codes and Kraft-McMillan and prepares Shannon-Fano-Elias and arithmetic coding.
