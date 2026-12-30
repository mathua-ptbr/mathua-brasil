# Correlated equilibrium and linear constraints

A correlated equilibrium allows a mediator to recommend actions according to a joint distribution over profiles. Players update their beliefs from their own recommendation and obey if following the recommendation is a best response. The set of correlated equilibria is defined by linear incentive constraints, so it can be computed by linear programming and it contains every Nash equilibrium.

## Correlated distributions over outcomes

A mediator chooses a probability distribution $p$ over strategy profiles with $p(s)\ge0$ and $\sum_s p(s)=1$. In a two-by-two game the four probabilities $p_{11},p_{12},p_{21},p_{22}$ sum to 100 percent, so if three are known the fourth is $100-p_{11}-p_{12}-p_{21}$. For example probabilities 20, 30 and 15 percent leave 35 percent for the remaining outcome. The distribution can place positive probability on profiles that are not Nash equilibria.

## Obedience constraints

For player $i$ and recommendation $s_i$, obedience means that following the recommendation gives at least as much conditional expected payoff as deviating to any alternative $s_i'$:
$$\sum_{s_{-i}}p(s_i,s_{-i})\bigl(u_i(s_i,s_{-i})-u_i(s_i',s_{-i})\bigr)\ge0.$$
In an $n$-player game with $m$ actions per player there are $m$ recommendations for each player and $m-1$ deviations per recommendation, hence $nm(m-1)$ incentive constraints in total. For two players with two actions each the count is $2\cdot2\cdot1=4$.

## Equilibrium payoff under a mediator

Once a correlated distribution is fixed, player $i$'s expected payoff is the probability-weighted average of payoffs over all profiles:
$$E[u_i]=\sum_{(s_i,s_{-i})}p(s_i,s_{-i})u_i(s_i,s_{-i}).$$
For example if a row player's four outcomes occur with probabilities 25,25,25,25 percent and payoffs 100,200,300,400, the expected payoff is $(2500+5000+7500+10000)/100=250$. Correlated equilibrium can improve every player's payoff over Nash equilibrium by coordinating recommendations.

## Definition

Let $G$ be a finite normal-form game. A correlated equilibrium is a probability distribution $p\in\Delta(S)$ over pure profiles such that for every player $i$, every recommendation $s_i$ in the support of the marginal of $p$ on player $i$, and every alternative $s_i'\in S_i$,
$$\sum_{s_{-i}}p(s_i,s_{-i})\bigl(u_i(s_i,s_{-i})-u_i(s_i',s_{-i})\bigr)\ge0.$$
The linearity of these inequalities in $p$ makes the set of correlated equilibria a convex polytope.

## Derivation

Condition on player $i$ receiving recommendation $s_i$. By Bayes' rule the conditional distribution over others is $p(s_{-i}\mid s_i)=p(s_i,s_{-i})/\Pr(s_i)$ when $\Pr(s_i)>0$. Obeying yields conditional expected payoff $\sum_{s_{-i}}p(s_{-i}\mid s_i)u_i(s_i,s_{-i})$, while deviating to $s_i'$ yields $\sum_{s_{-i}}p(s_{-i}\mid s_i)u_i(s_i',s_{-i})$. Multiplying the inequality by the positive marginal $\Pr(s_i)$ removes the denominator and gives the linear obedience constraint. Every Nash equilibrium is a correlated equilibrium by taking $p$ to be the product of the equilibrium mixed strategies.

## Worked example

In the chicken-type game
$$\begin{pmatrix}(0,0)&(1,2)\\(2,1)&(0,0)\end{pmatrix}$$
a mediator recommends the two asymmetric profiles $(R_1,C_2)$ and $(R_2,C_1)$ each with probability 50 percent, and recommends $(R_1,C_1)$ and $(R_2,C_2)$ with probability zero. If player 1 is told $R_1$, player 2 must be playing $C_2$ with probability 1, so obeying yields 1 while deviating to $R_2$ yields 2; this violates obedience, so this distribution is not a correlated equilibrium. Mixing in some probability on the symmetric profiles can restore obedience and raise both players' payoffs above the pure Nash outcome.

## Counterexample

A distribution that gives high expected payoffs need not satisfy obedience. In the coordination game
$$\begin{pmatrix}(4,4)&(0,0)\\(0,0)&(1,1)\end{pmatrix}$$
suppose the mediator recommends $(R_1,C_1)$ and $(R_2,C_2)$ with probabilities 0.1 and 0.9. If player 1 is told $R_1$, player 2 is certainly at $C_1$, so obeying gives 4 and deviating gives 0: obedience holds. If instead the mediator recommends $(R_1,C_2)$ and $(R_2,C_1)$ equally often, each player would infer the wrong action and deviate, so the distribution fails the obedience constraints even though it is a valid probability distribution.

### Common mistake

Students often check only that expected payoffs are attractive or that marginals look reasonable, without conditioning on each individual recommendation. Obedience must hold for every recommended action a player can receive, which is why the linear constraints multiply $p(s_i,s_{-i})$ by payoff differences.

## Related concepts

This lesson builds on Nash's existence theorem for finite games and Linear programming standard form.
