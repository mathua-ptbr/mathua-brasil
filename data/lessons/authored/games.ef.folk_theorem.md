# Folk theorem for repeated games

The folk theorem characterizes which payoff vectors can be sustained as equilibria of repeated games when players are sufficiently patient. The feasible set is the convex hull of stage-game payoffs, and the individually rational set imposes each player's minmax lower bound. Patient players can support many cooperative outcomes using credible punishment threats.

## Feasible payoffs and convex combinations

The set of feasible payoff vectors of a repeated game is the convex hull of the finite set of stage-game payoff profiles. A convex combination places weights $p$ and $1-p$ on two profiles with payoffs $A$ and $B$, yielding
$$V=pA+(1-p)B.$$
For example weights 60 percent on 200 and 40 percent on 50 yield $0.6(200)+0.4(50)=140$. Public randomization or time averaging across periods realizes such convex combinations.

## Long-run average payoffs and cycles

A repeated game that cycles through stage payoffs $a,b,c$ with equal time shares has long-run average payoff $(a+b+c)/3$. For example cycling through 12, 18 and 24 gives average 18. The folk theorem says any feasible payoff strictly above all players' minmax values can be approximated or achieved when discount factors are close enough to one. Cycles are a simple way to realize points inside the convex hull without a mediator.

## Individual rationality and minmax values

Individual rationality requires each player's equilibrium payoff to be at least that player's minmax value, the lowest payoff opponents can hold the player to. In a zero-sum stage game with row payoffs $\begin{pmatrix}a&b\\c&d\end{pmatrix}$, player 1's maximin lower bound is
$$\max\bigl(\min(a,b),\min(c,d)\bigr).$$
For example with $\begin{pmatrix}7&3\\5&6\end{pmatrix}$ the row minima are 3 and 5, so the maximin value is 5. Payoffs below a player's minmax cannot be enforced because the player could deviate to guarantee more.

## Definition

Given a finite stage game $G$, a payoff vector $v\in\mathbb{R}^N$ is feasible if $v$ belongs to the convex hull of $\{u(a):a\in\prod_i S_i\}$. It is individually rational if $v_i\ge\underline{v}_i$ for every player $i$, where $\underline{v}_i$ is player $i$'s minmax value in $G$. A folk theorem states that under suitable conditions such as full monitoring and finiteness of actions, every feasible and strictly individually rational payoff vector can be supported by a subgame-perfect equilibrium of $G^\infty(\delta)$ for all $\delta$ sufficiently close to one.

## Derivation

Feasibility follows from averaging stage profiles over time: if each profile is played a fraction of periods, the long-run average payoff is the corresponding convex combination. Individual rationality follows from a deviation: a player can always secure at least its minmax value in each period regardless of opponents' actions, so no equilibrium can give less. For sufficiency, construct trigger strategies that play a path realizing the target payoff and punish any deviation with a minmax profile for the deviator. As $\delta\to1$, the one-period deviation gain is finite while the discounted future punishment loss grows without bound in normalized value, so a finite $\delta$ threshold exists for each target.

## Worked example

A repeated-stage game has three pure payoff profiles for player 1: 12, 18 and 24. A cycle using each profile for one third of the periods has long-run average $(12+18+24)/3=18$. If player 1's minmax value is 8, the average 18 is individually rational. However, a target payoff of 5 is below the minmax value, so player 1 could guarantee at least 8 and a target of 5 cannot be an equilibrium payoff. A weighted combination placing 75 percent on 24 and 25 percent on 12 gives 21, another feasible individually rational point.

## Counterexample

The folk theorem requires individual rationality. In a two-player game where player 1's minmax value is 10, a payoff vector $(8,8)$ might be feasible as a convex combination of stage payoffs, but player 1 can guarantee at least 10 by playing a maximin strategy. Therefore $(8,8)$ cannot be supported by any equilibrium, regardless of how patient the players are. Feasibility alone is not enough.

### Common mistake

Students sometimes use only stage-game pure payoffs and miss convex combinations, or ignore the minmax bound and claim every convex combination is enforceability. Check both convex-hull membership and individual rationality, and remember that patience suffices for strict versions of these conditions.

## Related concepts

This lesson builds on Trigger strategies and patience thresholds.
