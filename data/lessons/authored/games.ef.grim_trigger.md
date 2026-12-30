# Trigger strategies and patience thresholds

A trigger strategy sustains cooperation by continuing to cooperate as long as everyone has cooperated and switching permanently to punishment after any deviation. Grim trigger is the harshest such rule. Cooperation is an equilibrium when the discounted gain from cooperating forever is at least the payoff from deviating once and then receiving permanent punishment, which gives a threshold on the discount factor.

## Patience threshold for grim trigger

Suppose cooperation pays $c$ per period, a one-period deviation pays $d$, and permanent punishment pays $p$ thereafter, with $d>c>p$. Cooperating forever is worth $c/(1-\delta)$, while deviating today is worth $d+\delta p/(1-\delta)$. Cooperation is sustainable when
$$\frac{c}{1-\delta}\ge d+\frac{\delta p}{1-\delta}
\quad\Longleftrightarrow\quad
\delta\ge\frac{d-c}{d-p}.$$
For example with $d=12$, $c=8$ and $p=2$, the threshold is $(12-8)/(12-2)=0.4$, or 40 percent. Any discount factor of at least 0.4 makes cooperation optimal.

## Value of deviating then serving punishment

If a player deviates today for $d$ and receives punishment payoff $p$ in every later period, the present value is
$$V_{\text{dev}}=d+\frac{\delta p}{1-\delta}.$$
With $\delta=a/b$ this equals $d+a p/(b-a)$. For example with $d=20$, $p=5$ and $\delta=4/5$, the value is $20+4\cdot5=40$. Comparing this deviation value with the cooperation value $c/(1-\delta)$ is equivalent to comparing the threshold $\delta$ with $(d-c)/(d-p)$.

## Net gain from deviating and punishment severity

The net present-value gain from deviating today relative to cooperating forever is
$$\Delta=\left(d+\frac{\delta p}{1-\delta}\right)-\frac{c}{1-\delta}.$$
With $\delta=4/5$ this simplifies to $d+4p-5c$. Cooperation is incentive compatible exactly when $\Delta\le0$. For example with $c=6$, $d=15$ and $p=1$, the gain is $15+4-30=-11$, so cooperation is strictly better; if punishment is weak at $p=5$, the gain becomes $15+20-30=5>0$ and cooperation breaks down.

## Definition

Let $G$ be an infinitely repeated game with discount factor $\delta\in(0,1)$. Grim trigger for player $i$ is the strategy: cooperate in period 0 and in every later period as long as every previous profile equals the cooperation profile; after any history containing a deviation, play the stage-game punishment action forever. A grim-trigger profile is a subgame-perfect equilibrium if neither player gains by deviating at any history, which reduces to the one-shot deviation inequality at the cooperation history and a stage-game Nash condition at punishment histories.

## Derivation

At a cooperation history, let the stage cooperation payoff be $c$, the best one-period deviation payoff be $d$ and the punishment payoff be $p$, with $d>c>p$ and punishment itself a stage equilibrium. Cooperating forever yields $V_C=c+\delta c+\delta^2c+\dots=c/(1-\delta)$. Deviating today then triggers punishment from next period, giving $V_D=d+\delta p+\delta^2p+\dots=d+\delta p/(1-\delta)$. The inequality $V_C\ge V_D$ is equivalent to $(1-\delta)c\ge(1-\delta)d+\delta p$, which rearranges to $\delta(d-p)\ge d-c$ and thus $\delta\ge(d-c)/(d-p)$. At any punishment history both players play a stage Nash equilibrium, so no further deviation is profitable there.

## Worked example

A stage game has cooperation payoff $c=6$, deviation payoff $d=14$ and punishment payoff $p=2$. The patience threshold is $(14-6)/(14-2)=8/12=2/3$, so cooperation is sustainable exactly when $\delta\ge2/3$. With $\delta=4/5$ the cooperation value is $6/(1/5)=30$, while deviating gives $14+(4/5)(2)/(1/5)=14+8=22$. The net gain from deviating is $22-30=-8$, so grim trigger sustains cooperation. If punishment paid $p=5$, deviating would yield $14+20=34>30$ and cooperation would fail.

## Counterexample

Grim trigger does not sustain cooperation when players are impatient. With the same payoffs $c=6$, $d=14$ and $p=2$, if $\delta=1/2$ the cooperation value is 12 while deviating gives $14+1\cdot2=16$, so a player prefers to defect immediately. Similarly if the stage punishment action is not a Nash equilibrium of the stage game, a player might deviate again during punishment, so the trigger profile need not be subgame perfect.

### Common mistake

Students often compare one-shot payoffs $c$ and $d$ without discounting future punishment, or use the wrong direction when checking $\delta\ge(d-c)/(d-p)$. Write both present values explicitly first, then cross-multiply only after confirming $1-\delta>0$ and $d>p$.

## Related concepts

This lesson builds on Infinitely repeated games and discounted payoffs. It provides the foundation for Folk theorem for repeated games.
