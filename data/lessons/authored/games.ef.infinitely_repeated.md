# Infinitely repeated games and discounted payoffs

When a stage game repeats without a known terminal date, players discount future payoffs by a factor $\delta\in(0,1)$. The discounted present value of an infinite stream converges because $\delta^T\to0$. Infinite horizons avoid the last-period unraveling effect and allow cooperation to be sustained when players are patient enough.

## Discounted present value of a constant payoff

If a player receives payoff $u$ in every period starting now and discounts by $\delta$, the present value is
$$V=\sum_{t=0}^{\infty}\delta^t u=\frac{u}{1-\delta}.$$
For example with $\delta=4/5$ and $u=30$, the value is $30/(1/5)=150$. If the same stream starts one period later, it is multiplied by $\delta$, giving $\delta u/(1-\delta)=120$. The geometric series converges because $|\delta|<1$.

## Continuation values and delayed payoffs

A continuation payoff promised from next period onward has present value $\delta u/(1-\delta)$ rather than $u/(1-\delta)$. With discount factor $\delta=a/b$, this equals
$$\frac{a\,u}{b-a}.$$
For example with $\delta=2/3$ and $u=10$, the immediate perpetuity is $10/(1/3)=30$ and the delayed stream is $(2/3)(30)=20$. Continuation values enter incentive comparisons because a deviation today changes payoffs from tomorrow onward.

## Alternating payoff streams

When payoffs alternate between $a$ in odd periods and $b$ in even periods with discount factor $\delta$, the present value sums two geometric series:
$$V=\frac{a+\delta b}{1-\delta^2}.$$
For example with $a=6$, $b=3$ and $\delta=1/2$, $V=(6+1.5)/(3/4)=10$. Equivalently, pair each odd period with the following even period to get a geometric series with ratio $\delta^2$. Alternating streams arise when play cycles through different stage profiles.

## Definition

An infinitely repeated game consists of a stage game $G$ played in periods $t=0,1,2,\dots$ with a common discount factor $\delta\in(0,1)$. A history at period $t$ is a sequence of $t$ past action profiles. A strategy maps each finite history to a stage action, and the discounted payoff of a path $(a^t)_{t\ge0}$ is
$$V=(1-\delta)\sum_{t=0}^{\infty}\delta^t u_i(a^t)$$
in normalized form or $\sum_{t=0}^{\infty}\delta^t u_i(a^t)$ in present-value form. This lesson uses the unnormalized present value, so a constant stream $u$ is worth $u/(1-\delta)$.

## Derivation

Let $V=\sum_{t=0}^{\infty}\delta^t u$. Multiply by $\delta$ to get $\delta V=\sum_{t=1}^{\infty}\delta^t u$. Subtracting yields $V-\delta V=u$, so $V=u/(1-\delta)$. For a delayed stream starting at $t=1$, the value is $\sum_{t=1}^{\infty}\delta^t u=\delta V=\delta u/(1-\delta)$. For an alternating stream, split into even and odd indices: $V=\sum_{k=0}^{\infty}\delta^{2k}a+\sum_{k=0}^{\infty}\delta^{2k+1}b=(a+\delta b)/(1-\delta^2)$.

## Worked example

A repeated game pays 50 per period under cooperation and has discount factor $\delta=3/4$. Cooperation forever is worth $50/(1-3/4)=200$. If a player deviates today for 80 and then receives 20 in every later period, the deviation value is $80+\delta\cdot20/(1-\delta)=80+(3/4)(80)=140$. Cooperation is better because $200>140$. The one-period delayed continuation of 50 is $(3/4)(200)=150$, which shows how patience scales future rewards.

## Counterexample

The geometric formula requires $|\delta|<1$. If $\delta=1$, a constant positive payoff stream diverges and present value is infinite. If $\delta=0$, only the current period matters, so every repeated game collapses to its stage game and no future reward can sustain cooperation. The infinite-horizon model is therefore not well defined without a discount factor strictly between zero and one.

### Common mistake

Students often forget to multiply by $\delta$ when a stream starts next period, or mix normalized and unnormalized payoffs in the same inequality. Decide once whether payoffs are raw present values or multiplied by $(1-\delta)$, then keep that convention throughout.

## Related concepts

This lesson builds on Finitely repeated games and unraveling. It provides the foundation for Trigger strategies and patience thresholds and Alternating-offer Rubinstein bargaining.
