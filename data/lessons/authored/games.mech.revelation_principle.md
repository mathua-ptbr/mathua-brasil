# Direct mechanisms and the revelation principle

The revelation principle states that any equilibrium outcome of any mechanism can be replicated by a direct mechanism in which agents report their types truthfully and are induced to do so by incentive compatibility. It simplifies mechanism design because the designer can restrict attention to direct, incentive-compatible mechanisms instead of all possible indirect games. The principle is about equilibrium outcomes, not about every detail of the original procedure.

## Direct mechanisms and type profiles

A direct mechanism asks each of $n$ agents to report a type from a finite type set of size $T$. With $n$ agents the number of possible type profiles is
$$T^n.$$
For example with $n=3$ agents and $T=4$ types each, there are $4^3=64$ type profiles. The mechanism assigns an outcome and payments to every reported profile. Because the revelation principle focuses on truthful reporting, the designer can treat the report profile as the type profile when analyzing outcomes.

## Incentive-compatibility constraints

For a direct mechanism to induce truthful reporting, each agent of each type must prefer reporting truthfully to every possible misreport. If an agent has $T$ possible types, each type has $T-1$ alternative misreports, giving $T(T-1)$ comparisons per agent. With $n$ agents the total number of such incentive constraints is
$$nT(T-1).$$
For example with $n=4$ agents and $T=5$ types, the count is $4\cdot5\cdot4=80$. Each constraint compares utility from truthful reporting with utility from a specific misreport holding the other agents' reports fixed.

## Expected utility under truthful reporting

Once a direct mechanism is incentive compatible, agents report truthfully and the designer can evaluate welfare under the true type distribution. If an agent receives utility $u_1$ in state 1 and $u_2$ in state 2, with state 1 occurring with probability $p$ percent, expected utility is
$$\frac{p}{100}u_1+\left(1-\frac{p}{100}\right)u_2.$$
For example with $p=40$, $u_1=120$ and $u_2=70$, expected utility is $0.4(120)+0.6(70)=90$. These expected payoffs can be compared with those of any indirect mechanism to verify equivalence.

## Definition

A direct mechanism for $n$ agents with type sets $\Theta_i$ consists of a report space $\prod_i\Theta_i$ and an outcome function $y\colon\prod_i\Theta_i\to Y$ together with transfer functions $t_i\colon\prod_i\Theta_i\to\mathbb{R}$. The mechanism is Bayes incentive compatible if for every agent $i$ and types $\theta_i,\theta_i'$,
$$E_{\theta_{-i}\mid\theta_i}\bigl[u_i(y(\theta_i,\theta_{-i}),t_i(\theta_i,\theta_{-i}),\theta_i)\bigr]\ge E_{\theta_{-i}\mid\theta_i}\bigl[u_i(y(\theta_i',\theta_{-i}),t_i(\theta_i',\theta_{-i}),\theta_i)\bigr].$$
The revelation principle states that for any mechanism and any equilibrium of it there exists a direct incentive-compatible mechanism inducing the same equilibrium outcome.

## Derivation

Given an indirect mechanism $M$ and an equilibrium strategy profile $s_i(\theta_i)$ of reports or actions, define a direct mechanism in which agent $i$ reports $\theta_i$ and the outcome is $y(\theta)=M(s_1(\theta_1),\dots,s_n(\theta_n))$. If reporting the true type were not optimal for some type in the new direct mechanism, the agent could instead report the type whose equilibrium mapping would yield a better deviation in $M$, contradicting that $s$ is an equilibrium of $M$. Hence the direct mechanism is incentive compatible and produces the same outcome on every type profile. Counting constraints follows because each of the $T$ types must be compared with each of the $T-1$ misreports for each of the $n$ agents.

## Worked example

A seller runs an indirect auction in which bidders submit bids and the highest bidder wins and pays a price determined by the rule. Suppose bidding truthfully is an equilibrium. The revelation principle constructs a direct mechanism where each bidder simply reports its value, and the allocation and payment equal those of the auction at the equilibrium bid profile. With $n=3$ bidders and $T=4$ possible types there are $4^3=64$ type profiles and $3\cdot4\cdot3=36$ incentive constraints. If truthful reporting yields 120 in the high state (probability 40 percent) and 70 in the low state, expected utility is $0.4(120)+0.6(70)=90$.

## Counterexample

The revelation principle does not claim that every indirect mechanism is itself truth-telling or that the direct mechanism preserves off-equilibrium behavior. For example an English auction has an equilibrium in weakly dominant bids, and the revelation principle only guarantees a direct mechanism replicating the equilibrium outcome, not that bidding behavior in the original auction equals truthful type reports. Also the principle applies to equilibrium outcomes; a non-equilibrium strategy profile of an indirect mechanism need not correspond to an incentive-compatible direct mechanism.

### Common mistake

Students sometimes think the revelation principle says all mechanisms are direct or that agents are forced to tell the truth. It says the designer can find an equivalent direct mechanism where truthfulness is incentive compatible, which is a restriction on outcomes rather than on the original procedure's description.

## Related concepts

This lesson builds on Bayesian Nash equilibrium and Strategy-proofness and Gibbard-Satterthwaite. It provides the foundation for Second-price Vickrey and ascending English auctions.
