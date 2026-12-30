# Global games and equilibrium selection

Global games perturb a coordination game with slight private noise about an underlying state. Carlsson and van Damme showed that as noise vanishes, unique equilibrium selection often emerges even when the limiting complete-information game has multiple equilibria. Players condition on private signals and the resulting posterior beliefs determine sharp thresholds for attacking or investing.

## Attack thresholds in coordination games

In a coordination game with state $\theta$, attacking pays $\theta-c$ while staying out pays an outside payoff $o$. Attacking is strictly better when
$$\theta-c>o\quad\Longleftrightarrow\quad \theta>c+o.$$
The smallest integer state at which attacking is strictly preferred is therefore $c+o+1$. For example with cost $c=12$ and outside payoff $o=5$, the threshold is 18. States above 18 support attack while states at or below 18 support staying out in a pure threshold strategy.

## Posterior beliefs about fundamentals

A player's belief about the fundamental state is a distribution over $\theta$. If the posterior is uniform on $[a,b]$, its mean is
$$\mathbb{E}[\theta]=\frac{a+b}{2}.$$
For example a uniform posterior on $[20,60]$ has mean 40. In global games with uniform noise, best-response thresholds depend on expectations of the state and on probabilities that opponents receive particular signals. The mean is a sufficient statistic for deciding whether the expected state exceeds a cost threshold.

## Weighted signal and prior means

When the posterior mean is a weighted average of a private signal $s$ and a prior mean $\mu$, with weight $p$ percent on the signal, then
$$\hat{\theta}=\frac{p}{100}s+\left(1-\frac{p}{100}\right)\mu.$$
For example with $p=70$, $s=80$ and $\mu=50$, the posterior mean is $0.7(80)+0.3(50)=71$. A more precise signal receives greater weight. In equilibrium each player attacks when its private posterior mean exceeds the effective cost threshold, which yields a cutoff signal that is unique under noisy global-game assumptions.

## Definition

A two-action global game has an unknown fundamental $\theta$ drawn from a prior, each player receives a private signal $x_i=\theta+\varepsilon_i$ with noise distribution $\varepsilon_i$ and chooses an action in $\{0,1\}$. Payoffs are $u_i(1,1,\theta)=\theta$, $u_i(1,0,\theta)=-c$, $u_i(0,\cdot,\theta)=0$ up to affine normalization. A threshold strategy attacks when the private signal (or posterior expected state) exceeds a cutoff $x^*$. In the limit of vanishing noise the unique cutoff selects an equilibrium of the underlying coordination game.

## Derivation

Given a private signal $x$, the player forms a posterior distribution over $\theta$ and over opponents' signals. If opponents use a threshold strategy with cutoff $x^*$, attacking is optimal when the expected payoff of attacking exceeds the payoff of staying out:
$$E[\theta\mid x]\Pr(\text{opponent attacks}\mid x)-c\Pr(\text{opponent does not attack}\mid x)\ge0.$$
Under the noise assumptions the cutoff solves the indifference equation and is unique by monotonicity of the left side in $x$. In the limiting case with common state and no noise the same inequality reduces to $\theta>c$ when opponents attack and no attack when opponents stay out, capturing equilibrium selection by iterated dominance. Posterior means follow from elementary expectation of a uniform or weighted distribution.

## Worked example

In a coordination game a player attacks at payoff $\theta-c$ and stays out for $o$, with $c=9$ and $o=4$. The threshold is solved by $\theta-c=o$, giving $\theta=13$, so the smallest integer state for strict attack is 14. If the player's posterior for $\theta$ is uniform on $[10,20]$, its mean is 15, which exceeds 13, so attacking is preferred in expectation. If the posterior uniform interval were $[8,16]$, its mean would be $12<13$ and staying out would be preferred under this mean comparison.

## Counterexample

Private information does not remove multiplicity when noise is too large or multiple equilibria remain symmetric. In a complete-information coordination game with $\theta$ known and in the range where both attacking all and staying out all can be equilibria depending on beliefs about opponents, selecting one equilibrium requires a theory of beliefs. Global games deliver unique selection only under specific noise and payoff conditions such as dominance regions at extreme states; without those regions the cutoff logic can fail.

### Common mistake

Students sometimes compare the private signal directly with the cost without updating for the prior or for noise, or compute the threshold using the wrong inequality direction. Separate the complete-information cutoff from the posterior-mean calculation and check whether attack payoff includes the chance opponents also attack.

## Related concepts

This lesson builds on Bayesian Nash equilibrium.
