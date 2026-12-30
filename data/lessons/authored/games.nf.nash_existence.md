# Nash's existence theorem for finite games

Nash's theorem guarantees that every finite normal-form game has at least one Nash equilibrium in mixed strategies. The result is a fixed-point theorem for a continuous map on a compact convex set. It explains why mixed strategies are essential: without them finite games such as matching pennies would have no equilibrium at all.

## Mixed-strategy simplices and product dimension

A player with $m$ pure strategies has mixed strategies forming the $(m-1)$-dimensional simplex
$$\Delta_m=\left\{(p_1,\dots,p_m):p_j\ge0,\ \sum_{j=1}^m p_j=1\right\}.$$
For $n$ players with $m$ strategies each, the product of the simplices has dimension $n(m-1)$. For example two players with five strategies each have $2(5-1)=8$ free probability parameters. This product set is compact and convex, which is the geometric setting for Kakutani's or Brouwer's fixed-point theorem.

## Best-response fixed points

For a finite game the best-response correspondence $BR\colon\prod_i\Delta(S_i)\rightrightarrows\prod_i\Delta(S_i)$ is nonempty, convex-valued and upper hemicontinuous because each player's expected payoff is linear in its own mixture. Kakutani's fixed-point theorem then supplies a fixed point $\sigma^*\in BR(\sigma^*)$, which is precisely a Nash equilibrium. The number of free probability parameters in a two-player game with $m$ and $n$ pure strategies is $(m-1)+(n-1)$, measuring the dimension of the domain on which the fixed point is sought.

## Finite games and pure profile counts

Existence is stated for finite games, where each $S_i$ is finite. Before passing to mixed strategies, a game with three players having $a,b,c$ pure strategies has $abc$ pure profiles; for instance $2\cdot3\cdot4=24$. The mixed extension keeps the same players and replaces each pure strategy simplex by a probability simplex, so the finite pure profile count is the number of payoff entries that define the game before mixing.

## Definition

A finite normal-form game has $N$ finite and each $S_i$ finite. Its mixed extension replaces each $S_i$ by $\Delta(S_i)$ and extends each payoff function multilinearly:
$$U_i(\sigma)=\sum_{s\in S}\left(\prod_j\sigma_j(s_j)\right)u_i(s).$$
Nash's existence theorem states that every finite normal-form game has at least one mixed-strategy Nash equilibrium $\sigma^*$ satisfying $U_i(\sigma_i^*,\sigma_{-i}^*)\ge U_i(\sigma_i,\sigma_{-i}^*)$ for every player $i$ and every $\sigma_i\in\Delta(S_i)$.

## Derivation

For each $\sigma$, define the best-response set $BR(\sigma)=\prod_i\arg\max_{\sigma_i\in\Delta(S_i)}U_i(\sigma_i,\sigma_{-i})$. Each factor is nonempty because a continuous function on a compact simplex attains a maximum. Because $U_i$ is linear in $\sigma_i$, each factor is convex. The maximum theorem for the continuous payoff functions gives upper hemicontinuity of the correspondence. Kakutani's fixed-point theorem for a nonempty compact convex set and a convex-valued upper hemicontinuous correspondence then yields $\sigma^*\in BR(\sigma^*)$. Thus no player can gain by unilateral deviation.

## Worked example

In matching pennies
$$\begin{pmatrix}(1,-1)&(-1,1)\\(-1,1)&(1,-1)\end{pmatrix}$$
neither player has a pure best-response pair, yet mixing 50-50 yields expected payoff 0 from either pure strategy for both players, so the unique equilibrium is the fully mixed profile. The mixed strategy of each player lies in the one-dimensional simplex $\Delta_2$, and the product strategy space is a segment of dimension $(2-1)+(2-1)=2$. The best-response correspondence maps the segment to itself with a fixed point at its midpoint.

## Counterexample

Existence can fail when strategy sets are infinite and payoff functions lack continuity or compactness. Consider a game where each player chooses a positive integer and the player choosing the larger integer wins 1 while the smaller loses 1. Every candidate profile can be improved by choosing one more, so no pure or mixed equilibrium exists. Finiteness of the strategy sets in Nash's theorem is therefore not a cosmetic hypothesis.

### Common mistake

Students sometimes interpret Nash's theorem as claiming a pure equilibrium exists, or think the theorem requires payoffs to be zero-sum. It guarantees a mixed equilibrium for every finite game and uses only finiteness plus the linear structure of expected payoff.

## Related concepts

This lesson builds on Indifference principle and support enumeration. It provides the foundation for Correlated equilibrium and linear constraints.
