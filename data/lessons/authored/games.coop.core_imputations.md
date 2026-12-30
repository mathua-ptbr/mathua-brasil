# Imputations and the core of a coalitional game

An imputation is a payoff vector that exhausts the grand coalition's value and gives every player at least its singleton value. The core strengthens individual rationality by requiring every coalition to receive at least what it could achieve on its own. Core allocations are stable against coalitional blocking, and the core can be empty when coalitions' demands cannot be reconciled.

## Efficiency and individual rationality

An imputation $x=(x_1,\dots,x_n)$ satisfies efficiency $\sum_{i\in N}x_i=v(N)$ and individual rationality $x_i\ge v(\{i\})$ for every player. In a three-player game with grand value $V$ and singleton values $v_1,v_2,v_3$, if players 1 and 2 receive their minimum $v_1$ and $v_2$, the largest possible payoff to player 3 is
$$x_3=V-v_1-v_2.$$
For example with $V=100$, $v_1=10$, $v_2=20$ and $v_3=15$, the largest $x_3$ is 70, which is at least $v_3=15$ and therefore defines a valid imputation.

## Coalition core constraints

The core consists of imputations $x$ satisfying $\sum_{i\in S}x_i\ge v(S)$ for every coalition $S\subseteq N$. For a pair coalition $\{1,2\}$ with value $v_{12}$, the constraint is $x_1+x_2\ge v_{12}$. If player 1 receives $x_1$ and player 2 has singleton value $v_2$, the smallest permissible payoff to player 2 is
$$x_2\ge\max(v_{12}-x_1,\ v_2).$$
For example with $v_{12}=90$, $x_1=50$ and $v_2=25$, the core needs $x_2\ge40$ and individual rationality needs $x_2\ge25$, so the binding lower bound is 40.

## Core nonemptiness in a symmetric game

Consider a symmetric three-player game where every pair has value $p$. Under equal division $x_i=V/3$, each pair receives $2V/3$, so the pair core constraints require $2V/3\ge p$, or
$$V\ge\frac{3p}{2}.$$
For example if $p=40$, the minimum grand-coalition value for the equal split to lie in the core is $3(40)/2=60$. At $V=60$ the equal split gives each player 20 and each pair 40, exactly meeting the pair value. Below $V=60$ summing the three pair constraints would require $2V\ge3p=120$, which is impossible, so no core allocation exists.

## Definition

An imputation in a TU game $v$ on player set $N$ is a vector $x\in\mathbb{R}^N$ satisfying efficiency $\sum_{i\in N}x_i=v(N)$ and individual rationality $x_i\ge v(\{i\})$ for all $i\in N$. The core of $v$ is the set of imputations satisfying the strong coalitional constraints $\sum_{i\in S}x_i\ge v(S)$ for every $S\subseteq N$. Equivalently $x$ is in the core if no coalition $S$ can improve on its allocation $x(S)$ by deviating to its own value $v(S)$.

## Derivation

For the pair coalition $\{1,2\}$ the core inequality is $x_1+x_2\ge v_{12}$. Given $x_1$ and individual rationality $x_2\ge v_2$, moving $x_1$ to the other side yields $x_2\ge v_{12}-x_1$, and intersecting with $x_2\ge v_2$ gives the lower bound $\max(v_{12}-x_1,v_2)$. For the symmetric three-player game under equal division $x_i=V/3$, the pair sum is $2V/3$, and setting it at least $p$ yields $V\ge3p/2$; all three pair constraints are identical by symmetry. If this inequality fails, every imputation gives some pair less than $p$, and that pair blocks.

## Worked example

A three-player game has grand value $V=120$ and singleton values $v_1=10$, $v_2=20$, $v_3=30$. The allocation $x=(30,30,60)$ is an imputation because $30+30+60=120$ and each component is at least its singleton value. Suppose pair $\{1,2\}$ has value 70. Then their allocation is only $30+30=60<70$, so coalition $\{1,2\}$ blocks $x$ and $x$ is not in the core. Raising $x_1+x_2$ to at least 70 would satisfy that pair's core constraint.

## Counterexample

The core can be empty even though imputations exist. In a symmetric three-player game with pair values $p=40$ and grand value $V=50$, any imputation sums to 50, so the three pair sums add to $2V=100$. If each pair had to receive at least 40, the three pair sums would total at least $120>100$, an impossibility. Thus no allocation satisfies all pair core constraints and the core is empty.

### Common mistake

Students sometimes check only efficiency and individual rationality and forget coalition constraints beyond singletons, or use $x_i>v(\{i\})$ when the core definition requires weak inequality. The core allows equality and requires all coalitions, not only the grand coalition and singletons.

## Related concepts

This lesson builds on Transferable-utility coalitional games. It provides the foundation for Balanced collections and the Bondareva-Shapley theorem, Excess vectors and the nucleolus, Supermodular convex cooperative games and Two-sided matching and Gale-Shapley deferred acceptance.
