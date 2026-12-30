# Bayesian Nash equilibrium

A Bayesian Nash equilibrium is a strategy profile in which each player's type-contingent action maximizes expected payoff given beliefs about opponents' types and strategies. It is the natural generalization of Nash equilibrium to incomplete information. Best-response thresholds and indifference beliefs are the main tools for finding equilibria in small Bayesian games.

## Best response to a belief about types

Suppose action $A$ pays $A_X$ against a high-type opponent and $A_Y$ against a low-type opponent, while action $B$ pays $B_X$ and $B_Y$. With belief $p$ percent that the opponent is high, action $A$ is at least as good as $B$ when
$$p(A_X-B_X)+(1-p)(A_Y-B_Y)\ge0.$$
If $A$ is better against high and $B$ is better against low, the indifference threshold is
$$p^*=\frac{100(B_Y-A_Y)}{(A_X-B_X)+(B_Y-A_Y)}.$$
For example with $A_X=150$, $A_Y=20$, $B_X=100$, $B_Y=80$, the threshold is $100(60)/(50+60)=54.55$ percent. Above this belief $A$ is optimal.

## Equilibrium payoff at an indifference belief

At the indifference belief both actions yield the same expected payoff, and that common value is the equilibrium payoff once the belief is interior. Using the same payoffs and solving for $p^*$, the expected payoff is
$$V= p^*A_X+(1-p^*)A_Y=p^*B_X+(1-p^*)B_Y.$$
For the earlier numbers $p^*=60/110$, $V=(60/110)(150)+(50/110)(20)\approx 90.91$. In equilibrium, types of the opponent must actually generate the belief used by the player, so the belief and mixing behavior must be mutually consistent.

## Ex ante expected payoffs across types

A Bayesian Nash equilibrium assigns an action to every type. If type high occurs with probability $p$ percent and equilibrium payoffs are $u_H$ and $u_L$, the ex ante expected payoff is
$$E[u]=\frac{p}{100}u_H+\left(1-\frac{p}{100}\right)u_L.$$
For example with $p=30$ percent, $u_H=120$ and $u_L=40$, the ex ante payoff is $0.3(120)+0.7(40)=64$. Ex ante payoffs are useful for evaluating mechanisms and welfare before types are realized.

## Definition

A pure Bayesian Nash equilibrium is a profile of type-contingent strategies $s^*=(s_i^*(\theta_i))_{i\in N}$ such that for every player $i$, every type $\theta_i$ with positive probability and every alternative action $a_i\in A_i$,
$$E_{\theta_{-i}\mid\theta_i}\bigl[u_i(s_i^*(\theta_i),s_{-i}^*(\theta_{-i}),\theta)\bigr]\ge E_{\theta_{-i}\mid\theta_i}\bigl[u_i(a_i,s_{-i}^*(\theta_{-i}),\theta)\bigr].$$
A mixed Bayesian Nash equilibrium allows each type to randomize and requires the same inequality for every action in its support.

## Derivation

For each player and each type, expected payoff of an action is linear in beliefs about the opponent's type, so the best-response correspondence can switch only where two actions yield equal expected payoff. Setting the two linear expressions equal and solving for the percentage belief $p$ gives the threshold formula. At an equilibrium where both actions are used by a player's type, the resulting belief must make that type indifferent; where the player chooses deterministically, the belief must lie on the corresponding side of the threshold. Combining these conditions for all types yields the equilibrium.

## Worked example

A player with two actions faces an opponent who is high with probability 40 percent. Payoffs are $A_X=140$ and $A_Y=20$ for action $A$, versus $B_X=80$ and $B_Y=60$ for action $B$. At $p=40$, action $A$ yields $0.4(140)+0.6(20)=68$ and action $B$ yields $0.4(80)+0.6(60)=68$, so the player is exactly indifferent. The indifference threshold is 40 percent because both actions yield 68. If the belief rose to 50 percent, action $A$ would yield 80 while $B$ would yield 70, so $A$ would be the unique best response.

## Counterexample

A profile in which each type is best responding against the prior rather than against the opponent's equilibrium strategy is not a Bayesian Nash equilibrium. Suppose the opponent's high type chooses action 1 and low type chooses action 2, so observing nothing still changes the distribution of actions. Evaluating best response against the raw type prior instead of the induced action distribution can select the wrong action and fail the mutual-consistency condition.

### Common mistake

Students often condition on the wrong information, for example averaging over all opponent types without using the player's own type or ignoring how the opponent's strategy maps types into actions. Always write the interim expected payoff conditional on the player's type and use the opponent's equilibrium strategy to map types to actions.

## Related concepts

This lesson builds on Bayesian games and private types. It provides the foundation for Signaling games and Spence education, Screening menus and adverse selection, Global games and equilibrium selection and Direct mechanisms and the revelation principle.
