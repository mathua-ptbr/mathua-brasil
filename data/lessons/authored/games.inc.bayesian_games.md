# Bayesian games and private types

Bayesian games model strategic situations in which players have private information about their own types or payoffs. Each player knows its own type and holds a common prior over all players' types. Strategies are functions from types to actions, and expected payoffs average over the conditional distribution of other players' types. This framework is the foundation for auctions, signaling, screening and reputation models.

## Types, priors and expected payoffs

Let player $i$'s type $\theta_i$ be drawn from a finite set $\Theta_i$ with a common prior $p(\theta)$. When player $i$ has payoff $u_i(a,\theta)$, an action's expected payoff given a prior over a binary opponent type with probabilities $p$ and $1-p$ is
$$E[u]=\sum_\theta p(\theta)u(a,\theta).$$
For example if the high type occurs with probability 60 percent and an action pays 50 against high and 20 against low, expected payoff is $0.6(50)+0.4(20)=38$. Players condition on their own type when choosing actions.

## Pure strategies of type-contingent plans

In a Bayesian game player $i$'s pure strategy maps every possible type $\theta_i\in\Theta_i$ to an action. If player $i$ has $t_i$ types and $a_i$ actions per type, the number of pure strategies is $a_i^{t_i}$. In a two-player game the number of pure strategy profiles is $a_1^{t_1}a_2^{t_2}$. For example if player 1 has 2 types and 3 actions while player 2 has 1 type and 4 actions, there are $3^2\cdot4^1=36$ pure profiles. The type-contingent plan must specify an action even for types that may not realize.

## Ex ante and interim expected payoffs

An interim payoff is computed conditional on a player's own type, while an ex ante payoff averages interim payoffs over the prior distribution of types. If an action pays $u_t$ on type $t$ and there are $n$ equally likely types, the ex ante payoff is
$$\frac{1}{n}\sum_{t=1}^n u_t.$$
For example with $n=4$ equally likely types and payoffs 20,26,32,38, the average is $(20+26+32+38)/4=29$. When payoffs form an arithmetic progression with first term $a$ and common difference $b$, the average is $a+b(n-1)/2$.

## Definition

A finite Bayesian game is a tuple $G=(N,(\Theta_i)_{i\in N},p,(A_i)_{i\in N},(u_i)_{i\in N})$ where $\Theta_i$ is player $i$'s finite type set, $A_i$ is player $i$'s finite action set, $p\in\Delta(\prod_i\Theta_i)$ is a common prior and $u_i\colon\prod_i A_i\times\prod_i\Theta_i\to\mathbb{R}$ is player $i$'s payoff. A pure strategy of player $i$ is a function $s_i\colon\Theta_i\to A_i$. Player $i$'s interim expected payoff from strategy profile $s$ given type $\theta_i$ is $E_{\theta_{-i}\mid\theta_i}[u_i(s_i(\theta_i),s_{-i}(\theta_{-i}),\theta)]$.

## Derivation

Bayes' rule gives the conditional distribution of opponents' types given player $i$'s own type:
$$p(\theta_{-i}\mid\theta_i)=\frac{p(\theta_i,\theta_{-i})}{p(\theta_i)}$$
whenever $p(\theta_i)>0$. Player $i$ evaluates an action by summing payoffs over opponent types with these conditional probabilities. Ex ante expected payoff is then obtained by averaging the interim payoffs over player $i$'s marginal type distribution $p(\theta_i)$. Since strategies map types to actions, counting pure plans multiplies the number of actions independently for each of the $t_i$ types, giving $a_i^{t_i}$.

## Worked example

A seller faces a buyer whose willingness to pay is 100 with probability 40 percent and 40 with probability 60 percent. If the seller posts price 80, it sells to the high type only, earning $(0.4)(80)+0.6(0)=32$. Posting price 40 sells to both types and earns 40. Thus price 40 gives higher expected revenue even though price 80 extracts more from one type. If the buyer instead chooses whether to inspect the good before buying, a type-contingent strategy specifies one action for the high type and one for the low type, automatically producing $2^2=4$ plans when there are two actions and two types.

## Counterexample

A strategy that ignores type information can fail to be optimal when types have different payoffs. Suppose an action pays 20 for the high type and 0 for the low type, while another pays 8 for both types. The first action is optimal for the high type because $20>8$, while the second is optimal for the low type because $8>0$. A single type-independent action cannot be a best response for both types simultaneously, which is why Bayesian strategies are type-contingent.

### Common mistake

Students sometimes average over all types when computing a type's best response instead of conditioning on the player's own type. The interim problem conditions on $\theta_i$, while the ex ante problem averages over $\theta_i$; mixing these two calculations produces wrong best responses.

## Related concepts

This lesson builds on Mixed strategies and expected payoffs and Bayes' theorem with priors. It provides the foundation for Bayesian Nash equilibrium.
