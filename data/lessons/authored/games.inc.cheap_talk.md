# Cheap talk and Crawford-Sobel partitions

Cheap talk is communication that carries no direct cost and no binding commitment, so messages are credible only if the informed sender has incentives to reveal information truthfully. In Crawford-Sobel models with a continuous state space and quadratic loss, equilibrium messages partition the state space into intervals. Cheap talk can still transmit partial information when sender and receiver interests are not too misaligned.

## Crawford-Sobel partitions and cut points

A deterministic cheap-talk strategy partitions the ordered state space into intervals, one per message. With $m$ states and $k$ nonempty contiguous intervals, a partition is determined by choosing $k-1$ cut points among the $m-1$ gaps between adjacent states, giving
$$\binom{m-1}{k-1}$$
partitions. For example with $m=6$ states and $k=3$ intervals the count is $\binom{5}{2}=10$. Each interval is one message cell and receiver action is constant on that cell.

## Babbling and uninformative equilibria

In a babbling equilibrium the receiver ignores the message and chooses a single optimal action based only on the prior. If that fixed action pays $a$ in state 1 and $b$ in state 2, and state 1 occurs with probability $p$ percent, the receiver's expected payoff is
$$\frac{p}{100}a+\left(1-\frac{p}{100}\right)b.$$
For example with $p=30$, $a=200$ and $b=50$, the payoff is $0.3(200)+0.7(50)=95$. Babbling always exists because if the receiver ignores messages, the sender is indifferent and any message rule is a best response.

## Value of information over babbling

With two equally likely states, full information lets the receiver select the optimal action in each state, yielding average payoff $(u_1+u_2)/2$ where $u_1$ and $u_2$ are the state-contingent full-information payoffs. If babbling yields $b$, the value of full information is
$$\frac{u_1+u_2}{2}-b.$$
For example with $u_1=300$, $u_2=100$ and $b=120$, the value is $200-120=80$. This difference is an upper bound on what any cheap-talk equilibrium can achieve relative to babbling.

## Definition

A cheap-talk game consists of a sender who observes a state $\theta\in\Theta$ drawn from a prior and sends a message $m\in M$ at no cost, and a receiver who observes $m$ and chooses an action $a\in A$. Payoffs are $u_S(\theta,a)$ and $u_R(\theta,a)$. A babbling equilibrium is one in which the receiver's action is constant in $m$; an informative equilibrium partitions $\Theta$ into message cells on which the sender reports differently. In the Crawford-Sobel quadratic-loss model, the sender's ideal action is $\theta+b$ and the receiver's ideal action is $\theta$.

## Derivation

If a message is sent on an interval $I$ of states, the receiver updates by Bayes' rule to the conditional distribution of $\theta$ given $\theta\in I$ and chooses the action maximizing expected payoff. In the quadratic-loss Crawford-Sobel model the receiver's optimal action is the conditional mean of $\theta$ on $I$, while the sender prefers the conditional mean plus bias $b$. For a message to be sent on $I$, the sender must prefer that message's induced action to the action induced by any other message for every state in $I$. With $k$ intervals on a uniform state space, boundary indifferences determine $k-1$ cut points, and the number of combinatorial partitions of $m$ discrete states into $k$ intervals is $\binom{m-1}{k-1}$.

## Worked example

A sender reports one of two messages about a state uniformly distributed on $\{1,2,3,4,5,6\}$. A partition into low and high intervals could be $\{1,2,3\}$ and $\{4,5,6\}$. If the receiver uses the interval mean, the implied actions are 2 and 5. For the partition to be an equilibrium, the sender must prefer the action 2 over 5 on states 1,2,3 and prefer 5 over 2 on states 4,5,6, which depends on the sender's bias. With no bias the sender prefers the action closer to the true state, so at state 3 the action 2 is closer than 5 and at state 4 the action 5 is closer than 2; the cut between 3 and 4 is consistent.

## Counterexample

Cheap talk can be entirely uninformative even when communication is free. If the sender's bias is larger than half the distance between the receiver's preferred actions on adjacent partition cells, the sender always wants to exaggerate the state and no nondegenerate partition satisfies sender incentive compatibility. Then only babbling equilibria exist. Also a single message used in all states is babbling regardless of the sender's preferences.

### Common mistake

Students sometimes assume free communication is automatically truthful or that more messages always improve information. Cheap talk is constrained by conflicting interests, and messages used on overlapping states must be incentive compatible for the sender, so partition cut points cannot be placed arbitrarily.

## Related concepts

This lesson builds on Perfect Bayesian equilibrium and belief updating.
