# Perfect Bayesian equilibrium and belief updating

Perfect Bayesian equilibrium combines sequential rationality with Bayes-consistent beliefs at every information set reached with positive probability. It is the standard solution concept for dynamic games with incomplete information such as signaling games. Off-path information sets require additional belief restrictions because Bayes' rule does not determine beliefs there.

## Bayes rule and posterior beliefs

Suppose a signal is sent by $h$ high types and $l$ low types in a population. The posterior probability that a signaler is the high type is
$$\Pr(H\mid\text{signal})=\frac{h}{h+l}.$$
For example if 60 high types and 140 low types send the signal, the posterior is $60/(60+140)=30$ percent. In general Bayes' rule multiplies prior probabilities by likelihoods and normalizes by the total probability of the signal. When the prior is not directly given as counts, convert joint frequencies to the same denominator before dividing.

## Sequential rationality given beliefs

At an information set where a receiver believes the sender is high with probability $p$ percent, an action paying $a$ against the high type and $b$ against the low type has expected payoff
$$E=\frac{p}{100}a+\left(1-\frac{p}{100}\right)b.$$
For example with $p=70$, $a=120$ and $b=30$, the expected payoff is $0.7(120)+0.3(30)=93$. The receiver chooses the action with the highest expected payoff under these beliefs, and the belief must match the sender's strategy via Bayes' rule wherever the information set is reached on path.

## Off-path beliefs and sequential rationality thresholds

For action $A$ paying $A_H$ against high and $A_L$ against low and action $B$ paying $B_H,B_L$, sequential rationality chooses $A$ when
$$p(A_H-B_H)+(1-p)(A_L-B_L)\ge0.$$
When $A$ is better against high and $B$ is better against low, the smallest belief $p$ supporting $A$ is
$$p^*=\frac{100(B_L-A_L)}{(A_H-B_H)+(B_L-A_L)}.$$
For example with $A_H=160$, $A_L=40$, $B_H=90$, $B_L=100$, the threshold is $100(60)/(70+60)=46.15$ percent. At an off-path information set any belief in $[0,1]$ is allowed by Bayes' rule, so a PBE can select different actions by choosing supporting beliefs.

## Definition

A perfect Bayesian equilibrium of a finite extensive-form game with incomplete information consists of a strategy profile $\sigma$ and a system of beliefs $\mu$ satisfying two conditions. Sequential rationality: at every information set, each player's action maximizes expected payoff given beliefs $\mu$ and opponents' strategies. Bayes consistency: at every information set reached with positive probability, $\mu$ is obtained from the prior and strategy profile by Bayes' rule. At zero-probability information sets $\mu$ is unrestricted except for being a probability distribution, though refinements may impose further restrictions.

## Derivation

Let an information set $I$ be reached with positive probability under $\sigma$. For each node $x\in I$ in the support of the sender's mixing, Bayes' rule gives
$$\mu(x\mid I)=\frac{\Pr(x\mid\sigma)}{\sum_{y\in I}\Pr(y\mid\sigma)},$$
where $\Pr(x\mid\sigma)$ is the product of the sender's action probabilities and prior along the path to $x$. This is exactly the count formula $h/(h+l)$ when all paths to the two types have equal prior weight. Given $\mu$, the receiver compares expected payoffs of actions by summing $\mu(x)u(\text{action},x)$ over nodes in $I$; sequential rationality requires the chosen action to maximize this sum. Combining these two steps at every information set defines a PBE.

## Worked example

A sender is high with prior probability 50 percent. High types always send signal S while low types send S with probability 20 percent. The joint probability of S is $0.5(1)+0.5(0.2)=0.6$, of which the high type contributes 0.5, so the posterior probability on high is $0.5/0.6=5/6\approx83.33$ percent. If the receiver's action pays 120 against high and 30 against low, its expected payoff is $(5/6)(120)+(1/6)(30)=105$. Choosing this action is sequentially rational at the information set after S.

## Counterexample

A strategy profile with sequentially rational actions but inconsistent beliefs is not a PBE. Suppose high types send S with probability 1 and low types send S with probability 1, yet the receiver after S believes the sender is high with probability 90 percent even though the prior is 50 percent. Because S is on path, Bayes' rule forces the posterior to equal the prior 50 percent, so the 90 percent belief violates Bayes consistency. Likewise an action at an off-path node must be optimal for some belief, not for an arbitrary belief unrelated to payoffs.

### Common mistake

Students often update beliefs by multiplying only prior and likelihood without normalizing, or forget that beliefs at unreached information sets can be chosen but must still make the prescribed action optimal. Also check that receiver best responses and sender best responses use the same equilibrium beliefs.

## Related concepts

This lesson builds on Signaling games and Spence education and Subgame-perfect Nash equilibrium. It provides the foundation for Separating, pooling and hybrid signaling equilibria, Cheap talk and Crawford-Sobel partitions and Reputation building under incomplete information.
