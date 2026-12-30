# Pure-strategy Nash equilibrium

A pure-strategy Nash equilibrium is a strategy profile in which no player can increase payoff by unilaterally changing strategy while the others stay fixed. It formalizes a self-enforcing prediction: once the profile is expected, every player's strategy is optimal. Pure equilibria may fail to exist, may be multiple or may coexist with mixed equilibria.

## Nash equilibrium as mutual best response

At a profile $(s_i,s_{-i})$, player $i$ has a profitable unilateral deviation exactly when some $s_i'\ne s_i$ satisfies $u_i(s_i',s_{-i})>u_i(s_i,s_{-i})$. In a two-by-two game the row player has at most one alternative row and the column player at most one alternative column, so the count of profitable deviations at a cell is 0, 1 or 2. The profile is a pure Nash equilibrium precisely when this count is zero.

## Counting pure Nash equilibria

In a two-by-two game with payoff pairs $(a,e)$, $(b,f)$, $(c,g)$ and $(d,h)$, a cell is a pure Nash equilibrium when the row payoff is weakly maximal in its column and the column payoff is weakly maximal in its row:
$$\text{(top-left)}\iff a\ge c\ \text{and}\ e\ge f.$$
The other three cells have analogous conditions. The total number of pure equilibria is the number of cells satisfying both inequalities, and it can range from zero to four when ties are allowed.

## Dominant-strategy equilibrium payoff

When row 1 strictly dominates row 2 and column 1 strictly dominates column 2, the unique pure Nash equilibrium is the top-left cell. The row player's equilibrium payoff is the top-left row payoff, obtained by adding the row dominance margin to the bottom-row payoff in that column. Strict dominance rules out any other pure or mixed equilibrium and makes the equilibrium payoff immediate.

## Definition

A pure strategy profile $s^*=(s_1^*,\dots,s_n^*)\in S$ is a Nash equilibrium if for every player $i$ and every alternative strategy $s_i\in S_i$,
$$u_i(s_i^*,s_{-i}^*)\ge u_i(s_i,s_{-i}^*).$$
The inequality uses weak comparison because a player with tied payoffs has no strict incentive to deviate. The equilibrium is strict if every inequality is strict for all $s_i\ne s_i^*$.

## Derivation

For each column of a two-player matrix, identify the row-player best response and mark it. For each row, identify the column-player best response and mark it. A cell with both marks is a pure Nash equilibrium because neither player can improve by switching to an alternative row or column while the other action is held fixed. This marking procedure is exactly the intersection of the two best-response correspondences and it exhausts all pure candidates.

## Worked example

In the game
$$\begin{pmatrix}(3,3)&(0,4)\\(4,0)&(1,1)\end{pmatrix}$$
check the top-left cell $(3,3)$: row 1 gives 3 against column 1 while row 2 gives 4, so the row player would deviate and top-left is not an equilibrium. At bottom-left $(4,0)$, row 2 is best against column 1 since $4>3$, but the column player prefers column 2 since $1>0$, so it is not an equilibrium either. At bottom-right $(1,1)$, row 2 is best since $1>0$ and column 2 is best since $1>0$, so bottom-right is the unique pure Nash equilibrium, with payoff 1 for each player.

## Counterexample

A game need not have a pure Nash equilibrium. In matching pennies
$$\begin{pmatrix}(1,-1)&(-1,1)\\(-1,1)&(1,-1)\end{pmatrix}$$
if the row player chooses row 1 the column player prefers column 2, if the column player chooses column 2 the row player prefers row 2, and continuing around the four cells produces a cycle with no fixed cell. This is why mixed strategies are needed even though the game is finite.

### Common mistake

Students often call a cell a Nash equilibrium when one player has no profitable deviation but the other does, or treat a weak tie as a profitable deviation. Check both players independently at the same profile, and remember that equality of payoffs means no deviation is profitable.

## Related concepts

This lesson builds on Best-response correspondences. It provides the foundation for Mixed strategies and expected payoffs, Potential games and congestion equilibria, Subgame-perfect Nash equilibrium and Evolutionarily stable strategies.
