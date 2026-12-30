# Strict dominance and dominant-strategy equilibria

Strict dominance is the strongest justification for choosing one strategy without knowing anything about opponents. When a strategy yields a strictly larger payoff than another against every possible opponent profile, no belief about opponents can make the worse strategy optimal. Iterated deletion of strictly dominated strategies then sharpens the prediction of a game without requiring equilibrium beliefs.

## Strictly dominant strategies

Player $i$'s strategy $s_i$ strictly dominates $s_i'$ when
$$u_i(s_i,s_{-i})>u_i(s_i',s_{-i})\quad\text{for every }s_{-i}\in S_{-i}.$$
In the two-column case, if $B$ pays $b_1$ on the left and $b_2$ on the right, a constant strategy $A$ with payoff $x$ strictly dominates $B$ precisely when $x>\max(b_1,b_2)$. The smallest integer $x$ is then $\max(b_1,b_2)+1$. A strategy that strictly dominates every other strategy is strictly dominant.

## Elimination of strictly dominated strategies

If a strategy is strictly dominated it can never be part of a best response, so removing it does not remove any pure or mixed Nash equilibrium. After removing one strictly dominated row and one strictly dominated column from an $m\times n$ game, the reduced game has $(m-1)(n-1)$ pure profiles. Iterating this operation is called iterated elimination of strictly dominated strategies. Under finiteness the surviving set does not depend on the order in which strictly dominated strategies are removed.

## Dominant-strategy equilibria and payoff gaps

A profile $s^*$ is a dominant-strategy equilibrium if each $s_i^*$ is a dominant strategy, not merely a best response to $s_{-i}^*$. Suppose row $B$ pays $b_1$ on the left and $b_2$ on the right, while row $A$ pays exactly $d_1$ more on the left and $d_2$ more on the right. Then $A$'s two payoffs are $b_1+d_1$ and $b_2+d_2$, and their sum is $b_1+b_2+d_1+d_2$. A dominant-strategy equilibrium, when it exists, survives every elimination order and is unique.

## Definition

For player $i$, strategy $s_i\in S_i$ strictly dominates $s_i'\in S_i$ if for all $s_{-i}\in S_{-i}$,
$$u_i(s_i,s_{-i})>u_i(s_i',s_{-i}).$$
Strategy $s_i$ is strictly dominant if it strictly dominates every other strategy in $S_i$. A pure strategy profile $s^*$ is a dominant-strategy equilibrium when each $s_i^*$ is strictly dominant for player $i$.

## Derivation

Fix a strategy $s_i'$ and let $s_i$ satisfy $u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})$ for every $s_{-i}$ with strict inequality at least once. For any mixed strategy $\sigma_{-i}$ with full support, taking expectations preserves the strict inequality, so $s_i$ yields strictly higher expected payoff than $s_i'$. Hence no best response can put positive probability on $s_i'$. Repeating this argument for every strictly dominated strategy proves that deleting them preserves all equilibria and all rationalizable strategies.

## Worked example

In the game
$$\begin{pmatrix}6&5\\2&3\end{pmatrix}$$
for the row player, row 1 strictly dominates row 2 because $6>2$ and $5>3$. The row player therefore chooses row 1 without knowing the column player's action. If instead row 2 paid $b_1=2$ and $b_2=3$ and row 1 paid $d_1=4$ more on the left and $d_2=2$ more on the right, then row 1 would pay 6 and 5, whose sum is 11, and row 1 would strictly dominate row 2.

## Counterexample

Two strategies can each be a best response to some opponent action without either dominating the other. In
$$\begin{pmatrix}4&0\\0&3\end{pmatrix}$$
for the row player, row 1 is best after left while row 2 is best after right, so neither row dominates the other. Also weak dominance does not justify the same strict deletion: if a strategy is only at least as good and equal on some columns, deleting it can remove equilibria.

### Common mistake

Students often declare a strategy dominant after checking it against only one opponent action, or confuse a Nash equilibrium with a dominant-strategy equilibrium. Dominance requires comparison against every possible opponent profile, while Nash equilibrium only requires being a best response to the equilibrium profile of the others.

## Related concepts

This lesson builds on Normal-form games and payoff matrices. It provides the foundation for Weak dominance and iterated elimination.
