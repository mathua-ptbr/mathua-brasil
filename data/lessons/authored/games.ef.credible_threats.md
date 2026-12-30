# Commitment, credible threats and Stackelberg leadership

Timing and commitment change strategic outcomes. A threat is credible only if carrying it out is optimal when the threatened event occurs. A first mover who can commit to an action before a rival responds becomes a Stackelberg leader and may gain by restricting its own future flexibility. Credible threats and commitments are therefore about altering the follower's incentives rather than merely announcing intentions.

## Stackelberg leadership with quantity competition

Two firms face inverse demand $P=A-Q$ and marginal cost $c$. The follower chooses quantity $q_2$ to maximize $(A-q_1-q_2-c)q_2$, giving the best response $q_2=(A-c-q_1)/2$. The leader anticipates this and maximizes $(A-q_1-q_2-c)q_1$, which yields
$$q_1=\frac{A-c}{2},\qquad q_2=\frac{A-c}{4}.$$
For example with $A=60$ and $c=4$ the residual intercept is 56, so the follower produces $56/4=14$ and the leader produces 28. Total output is 42, price is 18 and each firm's profit can be checked directly from demand.

## Credible threats and payoff comparisons

A threat to fight is credible when the threatening player prefers to carry it out at the node where it would be executed. If fighting yields payoff $f$ and accommodating yields $a$, the threat is credible exactly when $f-a\ge0$. For example $f=10$ and $a=8$ give an advantage of 2, so the threat is credible. If $f=8$ and $a=10$ the advantage is $-2$, so a rational player accommodates and the threat fails to be credible.

## Entry deterrence and commitment cost

Deterring entry can require a sunk investment such as capacity or advertising. Let monopoly profit be $M$, duopoly profit be $D$ and the commitment cost be $C$. The net gain from deterrence is
$$M-D-C.$$
For example with $M=500$, $D=180$ and $C=120$ the net gain is $500-180-120=200$, so deterrence is profitable. If the commitment cost rose to 350, the net gain would be $-30$ and the incumbent would prefer to accommodate entry.

## Definition

A strategy profile is sequentially rational at an information set if the prescribed action maximizes the acting player's continuation payoff given the strategies of the other players. A threat is credible if carrying it out is sequentially rational when the threatened node is reached. In a Stackelberg game, player 1 commits to a strategy $s_1$ first and player 2 observes $s_1$ before choosing $s_2$; the leader solves $\max_{s_1}u_1(s_1,BR_2(s_1))$.

## Derivation

For Stackelberg quantity competition, player 2's best response maximizes $q_2(A-q_1-q_2-c)$, a concave quadratic in $q_2$. Setting its derivative to zero gives $A-q_1-2q_2-c=0$, hence $q_2=(A-c-q_1)/2$. Substituting into the leader's payoff gives $\pi_1(q_1)=q_1(A-c-q_1-(A-c-q_1)/2)=q_1(A-c-q_1)/2$. This is concave in $q_1$ with derivative $(A-c-2q_1)/2$, so the maximum is at $q_1=(A-c)/2$. Substituting back yields $q_2=(A-c)/4$.

## Worked example

Suppose inverse demand is $P=100-Q$ and each firm has marginal cost 20, so $A-c=80$. The Stackelberg leader chooses $q_1=40$ and the follower chooses $q_2=20$. Market price is $100-60=40$. Leader profit is $(40-20)\cdot40=800$ and follower profit is $(40-20)\cdot20=400$. If instead the incumbent could deter a potential entrant by spending 150 on capacity, with monopoly profit 600 and duopoly profit 250, the net gain from deterrence is $600-250-150=200>0$.

## Counterexample

An announced threat is not automatically credible. In the entry game where the incumbent earns $f=100$ from fighting and $a=150$ from accommodating, fighting is strictly worse at the post-entry node, so the threat to fight is not credible despite any pre-entry announcement. Without a commitment device such as a contract or sunk capacity investment that changes $f$ or $a$, the entrant rationally expects accommodation.

### Common mistake

Students sometimes substitute the follower's reaction function into the leader's payoff incorrectly by treating the follower as a simultaneous player, or equate an announced threat with a committed action. Credibility requires checking the continuation node after entry, and Stackelberg leadership requires optimizing over the follower's best response.

## Related concepts

This lesson builds on Subgame-perfect Nash equilibrium.
