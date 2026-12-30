# Best-response correspondences

A best response is the foundation of strategic reasoning: it is a strategy that maximizes a player's payoff given a belief or a fixed action of the opponents. Collecting all payoff-maximizing strategies into a set-valued map gives the best-response correspondence. Nash equilibria are precisely profiles that lie in the intersection of all players' best-response correspondences.

## Best responses to a pure opponent action

Against a pure profile $s_{-i}$, player $i$'s best-response set is $\arg\max_{s_i\in S_i}u_i(s_i,s_{-i})$. For a row player facing the left column in a $2\times2$ game with left-column payoffs $a$ in row 1 and $c$ in row 2, the best-response payoff is $\max(a,c)$. Every action attaining the maximum belongs to the best-response correspondence, so ties produce multiple best responses.

## Best responses to a mixed opponent strategy

When the opponent plays a mixed strategy, player $i$ compares expected payoffs. If the opponent plays the left column with probability $p/100$ and the right column otherwise, action $A$ with payoffs $(a_1,a_2)$ yields
$$E[A]=\frac{p}{100}a_1+\left(1-\frac{p}{100}\right)a_2.$$
For instance if $p=50$, $a_1=390$ and $a_2=330$, the expected payoff is $(50\cdot390+50\cdot330)/100=360$. Linearity of expectation means each pure action's expected payoff is a weighted average of its column payoffs.

## Indifference thresholds between responses

If action $A$ has payoffs $(A_1,A_2)$ and action $B$ has payoffs $(B_1,B_2)$, with $A$ better against the left column and $B$ better against the right column, indifferences occurs when
$$p(A_1-B_1)+(100-p)(A_2-B_2)=0.$$
Solving for the percentage $p$ gives
$$p^*=\frac{100(B_2-A_2)}{(A_1-B_1)+(B_2-A_2)}.$$
Above $p^*$ the left-column advantage outweighs the right-column disadvantage and $A$ is the better response; below it $B$ is better.

## Definition

For player $i$ and a belief $\sigma_{-i}\in\prod_{j\ne i}\Delta(S_j)$, the best-response correspondence is
$$BR_i(\sigma_{-i})=\arg\max_{s_i\in S_i}\sum_{s_{-i}}\sigma_{-i}(s_{-i})\,u_i(s_i,s_{-i}).$$
For a pure opponent profile $s_{-i}$ this reduces to $\arg\max_{s_i}u_i(s_i,s_{-i})$. When the maximum is attained by several strategies the correspondence is multi-valued.

## Derivation

Expected payoff against a two-column mixed opponent is linear in the row player's action probabilities, so the maximum over the simplex of mixed strategies occurs at a pure action unless several pure actions tie. Hence to find $BR_i$ it suffices to compare the expected payoff of each pure strategy. Comparing actions $A$ and $B$ gives the linear difference
$$\Delta(p)=p(A_1-B_1)+(100-p)(A_2-B_2)/100,$$
which is affine in $p$, so it changes sign at most once and the threshold formula follows from $\Delta(p)=0$.

## Worked example

In the game
$$\begin{pmatrix}9&1\\3&7\end{pmatrix}$$
the row player faces the left column with payoffs 9 and 3, so the best response is row 1 with payoff 9. Against a mixed column playing left with probability 60 percent, row 1 yields $(60\cdot9+40\cdot1)/100=5.8$ and row 2 yields $(60\cdot3+40\cdot7)/100=4.6$, so row 1 remains the unique best response. The threshold where they tie solves $60(9-3)+(40)(1-7)$ after dividing by 100: $p(6)+(100-p)(-6)=0$ gives $p=50$ percent.

## Counterexample

A strategy that is a best response to one belief need not be a best response to another. In
$$\begin{pmatrix}5&0\\0&4\end{pmatrix}$$
row 1 is best when the column player plays left with high probability, while row 2 is best when the column player plays right with high probability. At the exact mixing probability making the two rows indifferent both rows are best responses, which is why the best-response set can have more than one element.

### Common mistake

A common slip is to compute the average of all four payoffs in a row when the opponent is not uniform, or to forget to compare only payoffs in the column the opponent actually plays. Weight each column payoff by the opponent's probability of that column before comparing actions.

## Related concepts

This lesson builds on Normal-form games and payoff matrices. It provides the foundation for Pure-strategy Nash equilibrium.
