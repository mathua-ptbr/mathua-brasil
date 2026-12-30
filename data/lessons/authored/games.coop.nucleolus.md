# Excess vectors and the nucleolus

The nucleolus selects a unique allocation in a cooperative game by lexicographically minimizing the worst coalitional dissatisfaction. For each coalition, excess measures how much more the coalition would have received by acting alone compared with its current allocation. The nucleolus first minimizes the maximum excess, then the second largest excess, and so on, yielding a point that lies in the core whenever the core is nonempty.

## Excess of a coalition

For a TU game $v$, an allocation $x$ and a coalition $S$, the excess is
$$e(S,x)=v(S)-\sum_{i\in S}x_i.$$
Positive excess means the coalition can do better on its own and could block $x$. For example if a two-player coalition has value $v(S)=90$ and its members receive 30 and 40, the excess is $90-30-40=20$. In a core allocation every coalition has excess at most zero because $x(S)\ge v(S)$ for all $S$.

## Least-core excess in a symmetric game

In a symmetric three-player game with grand value $V$ and pair value $p$, equal division assigns $V/3$ to each player. A pair receives $2V/3$, so its excess is
$$e_{\text{pair}}=p-\frac{2V}{3}.$$
For example with $p=60$ and $V=90$, each player receives 30, a pair receives 60, and the excess is $60-60=0$. If $V=75$, each receives 25, a pair receives 50, and the excess is $60-50=10>0$, showing that pairs are dissatisfied and the equal split is outside the core.

## Nucleolus in symmetric games

The nucleolus is invariant under permutations of players and satisfies efficiency. Therefore in a symmetric $n$-player game with grand value $V$ it must divide the surplus equally, giving each player
$$\phi_i^{\text{nuc}}=\frac{V}{n}.$$
For example with $n=4$ and $V=120$, each player receives 30. For any coalition $S$ of size $k$ the excess under this allocation is $v(S)-kV/n$; the nucleolus chooses the allocation whose excess vector is lexicographically smallest, and symmetry forces the equal division candidate.

## Definition

For a TU game $v$, an allocation $x$ and a coalition $S\subseteq N$, the excess is $e(S,x)=v(S)-x(S)$ with $x(S)=\sum_{i\in S}x_i$. For an imputation $x$, list the $2^n-1$ excesses in nonincreasing order to form the excess vector. The nucleolus is the imputation that lexicographically minimizes this vector. It exists and is unique for every finite TU game, and it belongs to the core whenever the core is nonempty.

## Derivation

Lexicographic minimization proceeds recursively: first minimize the largest excess over all imputations, then among minimizers minimize the second largest, and continue until the excess vector is unique. The feasible set is a compact polytope because imputations satisfy linear equalities and inequalities, and the lexicographic objective is continuous, so a minimizer exists. Symmetry of the game implies that permuting player labels preserves both the feasible set and the sorted excess vector, hence any asymmetry between two players produces a permutation with the same objective; convexity then makes the average symmetric allocation optimal as well, and uniqueness forces the nucleolus itself to be symmetric, so equal division is the only candidate.

## Worked example

A symmetric three-player game has grand value $V=90$ and every pair has value $p=40$. Equal division gives each player 30. A pair receives 60, so its excess is $40-60=-20$. A singleton receives 30 while its value is 0, so singleton excess is $0-30=-30$. The grand coalition excess is $90-90=0$. The excess vector sorted descending is $(0,-20,-20,-20,-30,-30,-30)$, and equal division is the symmetric nucleolus candidate.

## Counterexample

When the core is empty the nucleolus still exists but is not a core allocation. In a symmetric three-player game with pair value $p=60$ and grand value $V=90$, equal division gives each player 30 and every pair excess $60-60=0$, while the grand excess is 0; if instead $p=60$ and $V=60$, equal division gives each 20, pair receipts 40, and pair excess $20>0$. The nucleolus minimizes the maximum excess at 20, but no allocation can make all excesses nonpositive, so the core is empty.

### Common mistake

Students sometimes minimize only the maximum excess and stop, or use negative excess as evidence of instability. Positive excess indicates a blocking coalition; lexicographic minimization requires ordering all excesses and optimizing sequentially, not just checking whether the largest is zero.

## Related concepts

This lesson builds on Imputations and the core of a coalitional game.
