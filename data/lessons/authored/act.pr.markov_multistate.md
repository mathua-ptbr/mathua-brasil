# Markov multi-state insurance models

Many insurance contracts cover events beyond death, such as disability, recovery, retirement or long-term care. A Markov multi-state model represents the insured's status as a finite set of states and assigns one-year transition probabilities between them. Insurance benefits and premiums become functions of occupancy probabilities and transition events, which can be computed by matrix multiplication and state recursions.

## Two-step transition probability in a multi-state model

Consider a model with states active, disabled and dead. Let $p_{aa},p_{ad}$ be one-year probabilities from active to active and active to disabled, and let $p_{da},p_{dd}$ be probabilities from disabled to active and disabled to disabled; death is absorbing. If disabled is absorbing over two years, the two-step probability from active to disabled is $p_{aa}p_{ad}+p_{ad}p_{dd}$, representing either staying active then becoming disabled, or becoming disabled then remaining disabled. With $p_{ad}=0.05$ and $p_{da}=0.20$, $p_{aa}=0.95$ and $p_{dd}=0.80$ (if death is ignored), the two-step probability is $0.05(0.95)+0.05(0.80)=0.0875$.

## Expected duration until leaving a state

The expected time spent in a transient state before leaving follows a geometric series. If the one-year probability of remaining disabled is $p_{dd}<1$ and otherwise the life leaves the disabled state, the number of years spent disabled has mean $1/(1-p_{dd})$. With $p_{dd}=0.80$, the expected duration is 5 years. More generally, the matrix geometric series $\sum_{k\ge0}Q^k=(I-Q)^{-1}$ gives expected occupancy times for a transient-state matrix $Q$; each entry counts the expected number of visits or years spent in a state starting from another.

## Multi-state disability benefit present value

A multi-state benefit is valued by multiplying the relevant transition probability by the discount factor and benefit amount. If a disability benefit $B$ is paid at the end of the year upon transition from active to disabled, the expected present value for the first year is $Bv p_{ad}$. With $B=100{,}000$, $p_{ad}=0.05$ and $i=0.05$, this is $100{,}000(20/21)(0.05)=4{,}761.90$. If the benefit is payable for multiple years or on entry to a state, the calculation sums discounted probabilities of transition or occupancy events across durations, just as in a single-decrement model but with state-specific transition probabilities.

## Definition and notation

A Markov multi-state model specifies a finite set of states and one-year transition probabilities $p_{ij}$ from state $i$ to state $j$, collected in a row-stochastic transition matrix $P$ with rows summing to one. The $n$-step transition probabilities are entries of $P^n$. For transient states with submatrix $Q$ satisfying spectral radius less than one, the expected time spent in transient states before absorption is $(I-Q)^{-1}$. A benefit payment triggered by a transition or state occupancy has actuarial present value equal to the expected discounted benefit under the Markov model.

## Assumptions and scope

- The process is Markov: the next state's distribution depends only on the current state and not on the path used to reach it.
- Transition probabilities are nonnegative and each row sums to one, with absorbing states having self-transition probability one.
- Transitions and benefits occur at the stated discrete times, and discounting uses a constant interest rate unless the model specifies otherwise.
- Expected occupancy times $(I-Q)^{-1}$ require the transient submatrix $Q$ to have spectral radius less than one so the geometric series converges.

## Derivation

By the Markov property and the law of total probability, the two-step transition probability from $i$ to $j$ is $\sum_m p_{im}p_{mj}$, the $(i,j)$ entry of $P^2$. For the active-to-disabled example, only intermediate states active and disabled contribute, giving $p_{aa}p_{ad}+p_{ad}p_{dd}$. For expected time in a transient state, the total expected number of years in state $j$ starting from $i$ satisfies the linear system $N=I+QN$, hence $N=(I-Q)^{-1}$. A benefit payable on transition $i\to j$ at the end of the first year has present value expectation $Bvp_{ij}$ conditional on starting in state $i$.

## Worked example

Take $p_{ad}=0.05$, $p_{da}=0.20$ and absorbing death with $p_{aa}=0.95$, $p_{dd}=0.80$ (ignoring direct death to isolate the example). The two-step active-to-disabled probability is $0.95(0.05)+0.05(0.80)=0.0475+0.0400=0.0875$. If a disabled life remains disabled with probability 0.80 each year, the expected number of years spent disabled before leaving is $1/(1-0.80)=5$. A one-year disability benefit of $B=100{,}000$ paid at year end on active-to-disabled transition with $i=0.05$ has present value $100{,}000(20/21)(0.05)=4{,}761.90$. If the transition probability doubles to 0.10, the benefit value doubles to $9{,}523.81$.

## Counterexample

The Markov assumption fails if transition probabilities depend on duration in a state or on past states. For example, if a person who has been disabled for three years has a different recovery probability than a newly disabled person, a time-homogeneous one-year matrix $P$ gives the wrong multi-year probabilities. Likewise, if mortality depends on smoking history that is not a state, two lives in the same active state can have different probabilities. Another failure is using $(I-Q)^{-1}$ when a transient state has spectral radius one, for instance a state with no exit probability; then the expected duration is infinite and the matrix inverse does not exist.

## Common mistake

A common error is to add transition probabilities across paths incorrectly or to use one-step probabilities for multi-year events. The active-to-disabled probability over two years is not $2p_{ad}$; the correct expression accounts for staying active then transitioning and for transitions from disabled status, giving 0.0875 rather than 0.10 in the example. Another mistake is to pay a death or disability benefit on any path without weighting by the probability that the life is in the starting state at the beginning of the year; state occupancy probabilities must multiply transition probabilities in multi-year calculations.

## Related concepts

This lesson builds on Thiele's differential equation for continuous reserves and Markov chains. It supports later risk aggregation and capital applications in the domain.
