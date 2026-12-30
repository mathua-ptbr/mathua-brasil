# Weak dominance and iterated elimination

Weak dominance relaxes strict inequality to weak inequality everywhere with strict improvement in at least one contingency. It captures strategies that are never better for a player but may be strictly better in selected circumstances. Iterated deletion of weakly dominated strategies can narrow the set of equilibria, yet unlike strict deletion its result can depend on elimination order and can remove Nash equilibria.

## Weak dominance definition and boundary ties

Player $i$'s strategy $s_i$ weakly dominates $s_i'$ if
$$u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})\quad\text{for all }s_{-i},\qquad u_i(s_i,s_{-i})>u_i(s_i',s_{-i})\ \text{for some }s_{-i}.$$
If $B$ pays $b_1$ on the left and $d$ more on the right, so the right payoff is $b_1+d$, then a constant strategy paying $x$ weakly dominates $B$ at the boundary $x=b_1+d$. At lower $x$ the strategy is worse on the right, and at higher $x$ it is even stronger.

## Iterated elimination of weakly dominated strategies

Because a weakly dominated strategy may still be a best response to some belief, deleting it can remove a Nash equilibrium. The procedure is therefore used as an equilibrium refinement, often called iterative elimination of weakly dominated strategies, and the order of deletion matters. If $r$ rows and $c$ columns are deleted from an $m\times n$ game, the surviving number of pure profiles is $(m-r)(n-c)$; for one of each it is $(m-1)(n-1)$.

## Weak dominance and strict advantage counts

Weak dominance splits the opponent's actions into ties and strict wins. If strategy $A$ weakly dominates $B$ across $q$ opponent actions, tying on $t$ of them and strictly beating $B$ on the remaining actions, then the number of strict wins is $q-t$ and necessarily at least one. This bookkeeping is useful when checking a dominance claim in a larger table because every entry must satisfy one of the two relations.

## Definition

Strategy $s_i$ weakly dominates $s_i'$ if $u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})$ for every $s_{-i}\in S_{-i}$ and there exists at least one $s_{-i}$ for which the inequality is strict. A strategy is weakly dominant if it weakly dominates every other pure strategy. The strictness condition excludes trivial duplicates that are payoff-equivalent everywhere.

## Derivation

The definition is pointwise over opponent profiles. Given two strategies, form the payoff difference $\Delta(s_{-i})=u_i(s_i,s_{-i})-u_i(s_i',s_{-i})$. Weak dominance holds exactly when $\Delta(s_{-i})\ge0$ for every $s_{-i}$ and $\Delta(s_{-i})>0$ somewhere. For example if $s_i$ pays $(x,x)$ against two actions and $s_i'$ pays $(b_1,b_1+d)$, then $\Delta$ is $(x-b_1,x-b_1-d)$. Both components are nonnegative exactly when $x\ge b_1+d$, and at $x=b_1+d$ the first component is $d>0$ so strictness holds on the left column.

## Worked example

Consider the game
$$\begin{pmatrix}3&2\\1&2\end{pmatrix}.$$
Row 1 weakly dominates row 2 because $3>1$ on the left and $2=2$ on the right. Row 1 is not strictly dominant in the strict sense over the right column, so the equality matters. After deleting the weakly dominated row 2, the reduced one-row game has two profiles. If the original game had $m=6$ rows and $n=5$ columns and one weakly dominated row and one weakly dominated column are deleted, $(6-1)(5-1)=20$ profiles remain.

## Counterexample

Order dependence is real. In
$$\begin{pmatrix}2&2\\(2&1)\end{pmatrix}$$
for the row player, row 1 weakly dominates row 2. But if column 1 weakly dominates column 2, deleting row 2 first leaves both columns tied in row 1, after which either column can be deleted with different surviving payoffs. In matching pennies, deleting a strategy that ties on one column but loses on the other would be invalid because weak dominance requires never being worse.

### Common mistake

Students sometimes accept a strategy as weakly dominant when it is strictly better on one column and strictly worse on another, or forget that weak dominance requires at least one strict inequality. Always check both conditions across all opponent actions; equality everywhere is payoff equivalence, not dominance.

## Related concepts

This lesson builds on Strict dominance and dominant-strategy equilibria.
