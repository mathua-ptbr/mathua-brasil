# Alternating-offer Rubinstein bargaining

Rubinstein's alternating-offer model explains how two bargainers share a surplus when they take turns proposing and discount future agreement. Subgame perfection pins down a unique division without waiting costs differing across players. The proposer's advantage comes from making the first offer, while patience determines how the surplus splits.

## Equilibrium division with equal discount factors

If both players have discount factor $\delta$ and bargain over a pie of size 1, the first proposer offers the responder $\delta/(1+\delta)$ and keeps $1/(1+\delta)$. For a pie of size $P$ the first proposer receives
$$\frac{P}{1+\delta}=\frac{qP}{p+q}\quad\text{when }\delta=\frac{p}{q}.$$
For example with $\delta=3/4$ and $P=70$, the first proposer receives $70/(1+3/4)=40$. The responder accepts because $\delta/(1+\delta)\cdot P$ equals the discounted value of becoming proposer after a rejection.

## Delayed agreements and discounting

If agreement on surplus $S$ is reached after $k$ periods rather than immediately and both players discount by $\delta$, the present value is $\delta^k S$. With $\delta=1/2$ this is $S/2^k$. For example if $S=96$ and agreement occurs after $k=2$ periods, the present value is $96/4=24$. In equilibrium agreement occurs immediately because delay destroys surplus and gives the current proposer no advantage over making the same acceptable offer now.

## Breakdown risk as discounting

If bargaining ends between periods with probability $q$, or equivalently survives with probability $1-q$, a constant payoff $u$ received today and after each surviving round has expected present value
<!-- verify: geometric series requires 0 < q < 1; the blind sampler tests q = 2 outside the convergence region -->
$$\sum_{t=0}^{\infty}(1-q)^t u=\frac{u}{q}.$$
For example if breakdown probability is 5 percent and each surviving round pays 10, the expected value is $10/0.05=200$. Risk of breakdown makes current agreement more valuable in the same way a discount factor does.

## Definition

In the Rubinstein alternating-offer bargaining game, two players bargain over a surplus of size $P>0$ over periods $t=0,1,2,\dots$. In even periods player 1 proposes a split; in odd periods player 2 proposes. A responder either accepts, ending the game with the proposed split, or rejects and becomes the next proposer. A player with discount factor $\delta_i\in(0,1)$ evaluates a payoff $x$ received $t$ periods later at $\delta_i^t x$. The equilibrium concept is subgame-perfect equilibrium.

## Derivation

With equal discount factors $\delta$, let $x$ be the share the current proposer keeps and $1-x$ the share offered to the responder. If the responder rejects, then next period the responder becomes proposer and receives $x$ of the pie, worth $\delta x$ today. The responder accepts exactly when $1-x\ge\delta x$, so the proposer offers the smallest acceptable amount $1-x=\delta/(1+\delta)$. The proposer keeps $x=1/(1+\delta)$. This strategy is stationary and satisfies subgame perfection at every history because the continuation game has the same structure.

## Worked example

Two players bargain over a pie of size $P=90$ and both discount future payoffs by $\delta=2/3$. The first proposer offers the responder $\delta/(1+\delta)$ of the pie, which is $(2/3)/(5/3)=2/5$, or 36. The first proposer keeps $90-36=54$. If the responder rejects, next period the responder becomes proposer and can keep 54 of the pie, discounted to $(2/3)(54)=36$, exactly equal to the current offer, so the responder accepts.

## Counterexample

Immediate agreement fails if a player has all the bargaining power from an outside option or if discount factors create multiple equilibria under different acceptance conventions. For example in a one-period ultimatum game where the responder accepts any nonnegative offer, the proposer keeps the entire pie; the Rubinstein indifference condition breaks down because the rejection continuation is not a similar bargaining game. Likewise if one player has $\delta_1=0$, that player values only immediate payoff and the interior division formula no longer applies.

### Common mistake

Students often give the first proposer $\delta/(1+\delta)$ instead of $1/(1+\delta)$, reversing who has the first-mover advantage. Derive the offer from responder indifference in the next period, and check that the proposer keeps the larger share when $\delta<1$.

## Related concepts

This lesson builds on Infinitely repeated games and discounted payoffs.
