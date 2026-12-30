# Balanced collections and the Bondareva-Shapley theorem

The Bondareva-Shapley theorem characterizes when a cooperative game has a nonempty core through balanced collections of coalitions. A balanced collection assigns nonnegative weights to coalitions so that every player is covered exactly once. The theorem connects core nonemptiness to a family of linear inequalities, making the core amenable to linear programming duality.

## Balanced collections and weighted sums

A collection $\mathcal{B}$ of coalitions with weights $w_S\ge0$ is balanced if for every player $i$,
$$\sum_{S\ni i}w_S=1.$$
The Bondareva-Shapley core condition requires $\sum_{S\in\mathcal{B}}w_Sv(S)\le v(N)$ for every balanced collection. For the collection assigning weight $1/2$ to each of the three pairs in a three-player game with pair value $p$, the weighted sum is
$$\tfrac12 p+\tfrac12 p+\tfrac12 p=\frac{3p}{2}.$$
For example with $p=20$ the weighted sum is 30.

## Core surplus and the balanced inequality

For the three-pair balanced collection and grand value $V$, the Bondareva-Shapley inequality reads $3p/2\le V$. The surplus
$$V-\frac{3p}{2}$$
measures how much slack the grand coalition has above the balanced weighted sum. For example with $p=40$ and $V=80$, the weighted pair sum is 60, leaving surplus 20. A nonnegative surplus means this particular balanced inequality does not obstruct the existence of a core allocation.

## Shortfall and minimum grand value

If the balanced inequality fails, the shortfall is
$$\max\left(0,\ \frac{3p}{2}-V\right).$$
This is the smallest increase in the grand-coalition value needed to make the three-pair balanced inequality hold. For example with $p=50$ and $V=60$, the weighted pair sum is $75>60$, so the shortfall is $75-60=15$; raising $V$ to 75 restores the inequality. When $V$ is already at least $3p/2$, the shortfall is zero.

## Definition

A collection $\mathcal{B}\subseteq2^N\setminus\{\varnothing\}$ with weights $w_S\ge0$ for $S\in\mathcal{B}$ is balanced if $\sum_{S\ni i}w_S=1$ for every player $i\in N$. A game $v$ has a nonempty core if and only if for every balanced collection,
$$\sum_{S\in\mathcal{B}}w_Sv(S)\le v(N).$$
This is the Bondareva-Shapley theorem, which follows from the minimax theorem or linear programming duality applied to the core constraints.

## Derivation

The core requires $x(N)=v(N)$ and $x(S)\ge v(S)$ for all $S$. Multiply each coalition inequality by $w_S\ge0$ and sum. The left side becomes
$$\sum_{S}w_S x(S)=\sum_{i\in N}x_i\sum_{S\ni i}w_S=\sum_{i\in N}x_ix_i=x(N)=v(N)$$
by balance, so necessity of $\sum_Sw_Sv(S)\le v(N)$ is immediate. Sufficiency follows from the dual of the linear program that minimizes $x(N)-v(N)$ subject to coalition constraints; a balanced collection with a violated inequality provides a dual certificate of infeasibility, while absence of any violation produces a feasible core allocation. For the three-pair collection, each player lies in two pairs of weight $1/2$, so balance holds and the weighted sum is $3p/2$.

## Worked example

In a symmetric three-player game, every pair has value $p=30$ and the grand coalition has value $V=50$. The balanced collection with weight $1/2$ on each pair has weighted sum $(3/2)(30)=45\le50$, so this inequality passes. A second balanced collection with weight 1 on the grand coalition gives $V\le V$, which always holds. Since $V=50\ge45$, the obvious balanced obstruction is absent and the core contains allocations such as the equal split $(50/3,50/3,50/3)$ provided other coalition values satisfy their constraints.

## Counterexample

If $V=40$ with pair value $p=30$, the weighted sum is $45>40$ and the balanced inequality fails. Writing $x(N)=40$, if every pair required at least 30, summing all three pair inequalities would give $2x(N)=80\ge90$, a contradiction. Hence no core allocation exists. This witness shows how a balanced collection can certify core emptiness without enumerating all payoff vectors.

### Common mistake

Students sometimes confuse balanced collection weights with a probability distribution over coalitions or require weights to sum to one across coalitions. Balance is a condition on each player's total weight, and for the three-pair collection the weights sum to $3/2$ even though every player's coverage is exactly one.

## Related concepts

This lesson builds on Imputations and the core of a coalitional game and Strong duality.
