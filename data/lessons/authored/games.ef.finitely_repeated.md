# Finitely repeated games and unraveling

Finite repetition allows players to condition current play on past actions, but a known terminal date creates backward-induction pressure. In finitely repeated games with a unique stage-game equilibrium, cooperation unravels from the last period to the first. Total payoffs are undiscounted sums of stage payoffs over the known number of periods.

## Stage payoffs over a finite horizon

If a stage game is played for $T$ periods and yields payoff $u$ in every period, total payoff is $Tu$. For example $T=8$ and $u=6$ give 48. When payoffs vary across periods, total payoff is the sum $u_1+u_2+\dots+u_T$ rather than the product. Repetition with observable past actions enlarges the strategy space because a player's action can depend on the history of play.

## Unraveling and backward induction

Suppose a stage game has a unique Nash equilibrium payoff $d$ and mutual cooperation would pay $c>d$. In the final period cooperation cannot be sustained because it is the last chance and the stage Nash action is dominant there. Knowing the final period yields $d$, the penultimate period also has no future reward for cooperation and therefore yields $d$, and induction unravels cooperation across all $T$ periods. The unique subgame-perfect equilibrium payoff is $Td$. For example with $T=5$ and $d=3$ total payoff is 15 even if cooperation would pay 5 per period.

## Last-period deviation incentives

In the final period there is no continuation payoff to punish or reward play, so a player compares immediate deviation payoff $t$ with cooperation payoff $c$. The one-period gain from deviating is $t-c$. For example if cooperation pays 4 and deviation pays 9, the final-period gain is 5. In earlier periods this gain can be offset by future punishment, but with a sure end date backward induction removes that offset period by period.

## Definition

Let $G$ be a finite stage game played in periods $t=1,\dots,T$ where $T$ is finite and known. A repeated-game strategy for player $i$ maps every public history of past actions to an action in the stage game. Total undiscounted payoff is $\sum_{t=1}^T u_i(a^t)$. A strategy profile is a subgame-perfect equilibrium of the repeated game if its restriction to every history is a Nash equilibrium of the continuation game.

## Derivation

Prove by induction on the number of remaining periods that the stage-game Nash equilibrium is played in every remaining period. With one period left the statement is the definition of a stage-game equilibrium. Suppose it holds whenever at most $k$ periods remain and consider a history with $k+1$ periods left. Whatever action a player takes today, play in all later periods is determined by the induction hypothesis and yields the same continuation payoff independent of today's action. Hence today's optimal action must maximize the current period payoff and therefore must be a stage-game best response. Induction gives unraveling to the first period.

## Worked example

A prisoner's dilemma stage game pays 3 under mutual cooperation, 5 for unilateral defection against a cooperator, 2 under mutual defection and 0 for being exploited. The unique stage Nash equilibrium is mutual defection with payoff 2 each. In a game repeated $T=7$ times, backward induction says both defect in every period, so total payoff is $7\cdot2=14$ each. In the last period alone, deviating from cooperation would gain $5-3=2$ immediately with no future loss.

## Counterexample

Finite repetition does not always force unraveling when the stage game has multiple Nash equilibria or when players have imperfect monitoring and private information. For example in a stage game with two equilibria, an equilibrium can use one as reward and another as punishment, so history-dependent beliefs can sustain different outcomes even though the horizon is finite. The unraveling argument requires the stage continuation value to be uniquely determined at the end.

### Common mistake

Students sometimes think a long finite repetition behaves like an infinite one, or forget that the last period has no future punishment. Backward induction starts at the known terminal period and works backward, so the terminal condition determines whether cooperation survives.

## Related concepts

This lesson builds on Subgame-perfect Nash equilibrium. It provides the foundation for Infinitely repeated games and discounted payoffs and Reputation building under incomplete information.
