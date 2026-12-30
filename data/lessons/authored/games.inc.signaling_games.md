# Signaling games and Spence education

Signaling games explain how privately informed players communicate through costly actions. In Spence's job-market model, workers choose education and firms pay wages based on observed education. When education is more costly for low-productivity types than for high-productivity types, a costly signal can separate types even though education does not directly raise productivity.

## Mimicry cost and separation condition

Suppose the high type earns a wage premium $w$ from separating and the low type would need $e$ units of education at cost $c$ per unit to mimic. The low type's net gain from mimicking is
$$w-ce.$$
For example with a wage premium 50, education 4 units and low-type cost 12 per unit, the gain is $50-12(4)=2>0$, so the low type would mimic and separation fails. Separation requires the gain to be nonpositive, that is $ce\ge w$. The single-crossing condition is that low types have higher marginal cost of education than high types.

## Separating payoffs net of education cost

The high type's separating payoff is the separating wage minus its education cost,
$$u_H=w_H-c_H e.$$
For example with $w_H=300$, $c_H=10$ and $e=6$, the payoff is $300-60=240$. A separating equilibrium requires both incentive constraints: the high type must prefer separating to pooling, and the low type must prefer pooling to mimicking. Because the high type has lower signaling cost, separation can satisfy both constraints at an education level that is too expensive for the low type.

## Minimum education for credible separation

When the wage premium is $w$ and the low type's marginal cost is $c$, the smallest integer education level that deters mimicry solves $ce\ge w$, namely $e_{\min}=\lceil w/c\rceil$. For example with $w=84$ and $c=7$, the minimum is $e=12$. If the high type's cost is lower, the same $e$ is affordable for the high type and separation can be supported. The exact threshold is a condition on total cost, not on the wage alone.

## Definition

A signaling game has a sender with private type $\theta\in\{H,L\}$ drawn from a prior, a set of messages $m\in M$ with signaling cost $c(\theta,m)$ and a receiver who observes $m$, updates beliefs by Bayes' rule and chooses an action. A separating equilibrium assigns different messages to $H$ and $L$, a pooling equilibrium assigns the same message to both types and a hybrid equilibrium mixes. In the Spence two-type model with education $e$, payoffs are $w(\theta,e)-c(\theta,e)$ for workers and production value minus wage for firms.

## Derivation

In a separating equilibrium with high type choosing $e_H$ and low type choosing $e_L$, each type must prefer its assigned action. The low type does not mimic the high type when its gain $w_H-w_L-c_L(e_H)$ is at most zero, and the high type does not mimic the low type when $w_H-w_L\ge c_H(e_L)-c_H(e_H)$. With linear costs $c_\theta(e)=c_\theta e$ and $e_L=0$, these inequalities reduce to $c_L e_H\ge w_H-w_L$ and $c_H e_H\le w_H-w_L$. A separating $e_H$ exists exactly when $c_H\le c_L$, which is the single-crossing condition.

## Worked example

High and low types produce output 300 and 120 respectively. Low-type education costs 15 per unit and high-type costs 6 per unit. If the high type chooses $e=14$ units while the low type chooses 0, the low type's mimicry cost is $15(14)=210$, which exceeds the wage premium $300-120=180$, so the low type does not mimic. The high type's separating payoff is $300-6(14)=216$, compared with pooling wage 120 if pooling were believed to be low. Separation is therefore consistent with both incentives.

## Counterexample

Signaling fails when the cost ordering is reversed. If low types found education cheaper than high types, then any education level the high type could use to separate would be even cheaper for the low type to mimic, so separation could not be sustained. In that case only pooling or hybrid equilibria may remain. Costly signaling requires a cost or benefit difference correlated with the private type.

### Common mistake

Students sometimes treat the wage premium as the full benefit of education without subtracting education cost, or apply the separating condition to the high type's cost instead of the low type's cost. Deterring mimicry is about the low type's cost, while affordability for the high type uses the high type's cost.

## Related concepts

This lesson builds on Bayesian Nash equilibrium and Extensive-form games and information sets. It provides the foundation for Perfect Bayesian equilibrium and belief updating.
