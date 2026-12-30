# Moral hazard and hidden-action contracts

Moral hazard occurs when an agent's action is unobservable to the principal and the agent bears less than the full cost of effort. Contract design must make high effort incentive compatible by tying compensation to observable outcomes such as success or output. The optimal contract balances risk sharing with incentives and may leave the agent with a rent because of limited liability.

## Incentive compatibility and minimum bonus

Suppose high effort yields success probability $p_H$ percent and low effort yields $p_L$ percent, with effort costs $c_H$ and $c_L$. A bonus $B$ paid only on success gives expected payoff $\frac{p}{100}B-c$ under effort level with probability $p$. High effort is incentive compatible when
$$\frac{p_H}{100}B-c_H\ge\frac{p_L}{100}B-c_L,$$
which solves to
$$B\ge\frac{100(c_H-c_L)}{p_H-p_L}.$$
For example with $p_H=70$, $p_L=30$, $c_H=12$ and $c_L=4$, the minimum bonus is $100(8)/40=20$. At $B=20$ the agent is indifferent and any larger bonus strictly favors high effort.

## Principal's expected profit

When the project succeeds with probability $p$ percent, yields value $V$ on success and the agent receives bonus $b$ only on success, the principal's expected profit is
$$E[\pi]=\frac{p}{100}(V-b).$$
For example with $p=60$, $V=500$ and $b=80$, expected profit is $0.6(420)=252$. If the project fails, no value is produced and no bonus is paid, so the principal keeps nothing in that state. The contract must also satisfy the agent's participation constraint if the agent can reject the contract.

## Agent rent and limited liability

If the bonus can only be nonnegative (limited liability), the agent's expected utility under high effort is
$$u_A=\frac{p}{100}B-c_H.$$
When the incentive-compatible bonus leaves this value strictly positive, the agent earns an information rent. For example with $p=50$, $B=40$ and $c_H=10$, expected utility is $0.5(40)-10=10$. A contract that paid a fixed wage would not depend on success, so it could not punish low effort and would induce low effort unless monitoring were possible.

## Definition

A principal-agent moral-hazard problem has a risk-neutral principal who offers a contract and an agent who chooses an unobservable effort $e\in\{L,H\}$. Effort determines a probability distribution over observable outcomes; let $p_e$ be the probability of success. The agent has effort cost $c_e$ and utility $w-c_e$ with limited liability $w\ge0$ if imposed. A contract specifies payments contingent on observed outcomes. It is incentive compatible if the agent weakly prefers $H$ to $L$ and individually rational if the agent's expected utility is at least its outside option.

## Derivation

Expected utility of the agent under success probability $p_e$ and bonus $B$ is $(p_e/100)B-c_e$. Comparing high and low effort gives the incentive-compatibility inequality $(p_H/100)B-c_H\ge(p_L/100)B-c_L$. Subtracting $(p_L/100)B$ from both sides and moving costs yields $((p_H-p_L)/100)B\ge c_H-c_L$, and multiplying by $100/(p_H-p_L)>0$ gives the minimum bonus formula. The principal's expected profit is $(p_H/100)(V-B)$ when the agent supplies high effort because on success the principal keeps $V-B$ and on failure keeps zero.

## Worked example

A principal wants an agent to work hard. High effort succeeds with probability 60 percent at cost $c_H=8$, while low effort succeeds with probability 20 percent at cost $c_L=2$. Incentive compatibility requires $(0.6-0.2)B\ge6$, so $0.4B\ge6$ and $B\ge15$. If the project pays $V=100$ on success and the principal sets $B=15$, the agent's expected utility is $0.6(15)-8=1$, leaving a small rent, while the principal's expected profit is $0.6(100-15)=51$.

## Counterexample

A fixed wage cannot solve moral hazard when effort is unobservable and the agent dislikes effort. If the agent receives the same payment regardless of success, its expected payoff is $w-c_e$, which is strictly higher under low effort because $c_L<c_H$, so the agent chooses low effort. Similarly a bonus too small to satisfy the incentive inequality lets the agent shirk even if success is valuable to the principal.

### Common mistake

Students often multiply the full bonus by probability in the incentive comparison but forget to multiply both probabilities by the same factor, or omit effort costs. Write the two expected utilities explicitly before subtracting; the probability difference and cost difference then determine the minimum bonus cleanly.

## Related concepts

This lesson builds on Screening menus and adverse selection.
