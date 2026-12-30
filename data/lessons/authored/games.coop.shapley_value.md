# Shapley value and marginal contributions

The Shapley value is a unique imputation satisfying efficiency, symmetry, dummy-player and additivity axioms. It interprets each player's value as the average marginal contribution over all possible orders in which players might join the grand coalition. The formula is fundamental for cost allocation, voting power and cooperative bargaining.

## Shapley value from marginal contributions

For an $n$-player game the Shapley value of player $i$ is
$$\phi_i(v)=\sum_{S\subseteq N\setminus\{i\}}\frac{|S|!(n-|S|-1)!}{n!}\bigl(v(S\cup\{i\})-v(S)\bigr).$$
For three players the weights are $1/3$ for the empty coalition, $1/6$ for each singleton and $1/3$ for each pair. A symmetric game with $v(\{i\})=0$, every pair value $p$ and grand value $V$ gives
$$\phi_i=\frac13(0)+\frac16(p-0)+\frac16(p-0)+\frac13(V-p)=\frac{p}{3}+\frac{V-p}{3}=\frac{V}{3}.$$
The pairwise value $p$ cancels because it is shared symmetrically and the total value is split equally. For example with $p=24$ and $V=90$, each player receives 30.

## Shapley value of a quadratic game

For the game $v(S)=a|S|+b|S|^2$, adding a player to a coalition of size $k$ changes value by
$$v(S\cup\{i\})-v(S)=a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
In a uniformly random ordering of $n$ players, the number $k$ of players preceding player $i$ is uniform on $0,1,\dots,n-1$. Averaging $2k+1$ gives
$$\frac1n\sum_{k=0}^{n-1}(2k+1)=n,$$
so every player's Shapley value is $a+bn$. For example with $a=10$, $b=2$ and $n=4$, each player receives $10+2(4)=18$, and the four values sum to $72=v(N)$ since $10(4)+2(16)=72$.

## Linearity of the Shapley value

The Shapley value is additive across games: if player $i$ has value $a$ in game $v$ and value $b$ in game $w$, then in the sum game $(v+w)(S)=v(S)+w(S)$ the Shapley value is
$$\phi_i(v+w)=\phi_i(v)+\phi_i(w)=a+b.$$
For example if $\phi_1(v)=25$ and $\phi_1(w)=18$, then $\phi_1(v+w)=43$. Linearity follows immediately from the marginal-contribution formula because marginal contributions add pointwise over coalitions. This axiom is one of the four that uniquely characterize the Shapley value.

## Definition

For a TU game $v$ on player set $N$ with $n=|N|$, the Shapley value assigns each player $i$ the number
$$\phi_i(v)=\sum_{S\subseteq N\setminus\{i\}}\frac{|S|!(n-|S|-1)!}{n!}\bigl(v(S\cup\{i\})-v(S)\bigr).$$
Equivalently, average the marginal contribution $v(P_i\cup\{i\})-v(P_i)$ over all $n!$ permutations of $N$, where $P_i$ is the set of players preceding $i$ in the permutation. The value satisfies efficiency, symmetry, the dummy-player property and additivity.

## Derivation

Group permutations by the set $S$ of players that precede player $i$. For a fixed $S$ of size $k$, the players of $S$ can be ordered in $k!$ ways and the remaining $n-k-1$ players in $(n-k-1)!$ ways, so the fraction of all $n!$ permutations with predecessor set $S$ is $k!(n-k-1)!/n!$. Player $i$'s marginal contribution is always $v(S\cup\{i\})-v(S)$, so summing over $S$ gives the formula. For $n=3$: $S=\varnothing$ has weight $1/3$, each singleton weight $1/6$ and the pair of other players weight $1/3$, matching the three-player expression.

## Worked example

Consider a three-player production game with no singleton value, pair values $p=30$ and grand value $V=120$. For player 1 the marginal contribution is 0 when starting alone, 30 when joining one of players 2 or 3, and $120-30=90$ when joining both. The weights are $1/3$ on the empty predecessor set, $1/6$ on each singleton predecessor set and $1/3$ on the pair predecessor set:
$$\phi_1=\frac13(0)+\frac16(30)+\frac16(30)+\frac13(90)=5+5+30=40.$$
By symmetry each player receives 40 and the three values sum to 120.

## Counterexample

The Shapley value need not lie in the core of a general TU game. In a three-player game where the grand coalition is worth 0 but each pair is worth 30 and singletons are 0, symmetry gives each player 0 from the Shapley value while pairs can earn 30 together. An allocation giving each 0 is blocked by any pair, so the Shapley value is outside an empty core. The core existence condition is separate from the Shapley axioms.

### Common mistake

Students often average a player's marginal contribution over only coalition sizes weighted equally rather than weighting by the number of orderings, or confuse the Shapley value with the average of $v(S)/|S|$ over coalitions containing the player. Use the permutation weights $|S|!(n-|S|-1)!/n!$ exactly.

## Related concepts

This lesson builds on Transferable-utility coalitional games and Factorials. It provides the foundation for Weighted voting games and Banzhaf power index and Supermodular convex cooperative games.
