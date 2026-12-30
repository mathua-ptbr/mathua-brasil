# Separating, pooling and hybrid signaling equilibria

Signaling games often have multiple equilibrium types distinguished by how much information the signal reveals. A separating equilibrium uses different signals for each type, a pooling equilibrium uses one signal for all types and a hybrid equilibrium uses mixing by at least one type. Which equilibrium exists depends on the prior, the cost structure and the receiver's responses to off-path signals.

## Separating equilibrium payoffs and incentives

In a separating equilibrium the high type chooses an education level that signals its type, earning wage $w_H$ and paying cost $c_H e$, while the low type chooses no costly signal and earns $w_L$. The high type's net separating advantage over pooling is
$$(w_H-c_H e)-w_L.$$
For example with $w_H=420$, $w_L=180$, $c_H=12$ and $e=15$, the net advantage is $420-180-180=60$. Separation also requires the low type not to mimic the high type's signal, so the low type's cost $c_L e$ must be at least $w_H-w_L$.

## Pooling equilibrium and the pooling wage

In a pooling equilibrium both types choose the same signal and the receiver pays the expected productivity based on the prior. If the high type has prior probability $p$ percent and productivities are $w_H$ and $w_L$, the pooling wage is
$$w_{\text{pool}}=\frac{p}{100}w_H+\left(1-\frac{p}{100}\right)w_L.$$
For example with $p=40$, $w_H=250$ and $w_L=150$, the pooling wage is $0.4(250)+0.6(150)=190$. Pooling is sustained if neither type prefers to deviate to another signal given the receiver's off-path beliefs.

## Incentive-compatible education threshold

With equal priors on high and low types, the pooling wage is $(w_H+w_L)/2$. For the low type not to mimic the high type's separating education $e$, its mimicry payoff $w_H-c_L e$ must be at most the pooling payoff, so
$$e\ge\frac{w_H-w_{\text{pool}}}{c_L}=\frac{w_H-w_L}{2c_L}.$$
For example with $w_H=300$, $w_L=100$ and $c_L=20$, the pooling wage is 200, and the minimum separating education is $(300-200)/20=5$ units. At $e=5$ the low type is exactly indifferent and any larger education strictly deters mimicry.

## Definition

In a two-type signaling game with types $\{H,L\}$, a Bayes-Nash or perfect Bayesian equilibrium is separating if the high and low types choose different signals, pooling if they choose the same signal and hybrid if at least one type mixes and signals partially reveal type. A separating equilibrium must satisfy incentive compatibility for both types given receiver beliefs that equal the true type on each signal, while a pooling equilibrium requires receiver beliefs equal to the prior on the common signal and suitable off-path beliefs.

## Derivation

Separating incentives compare the payoff from the assigned signal with the payoff from mimicking the other type. With linear education costs, high type separating gives $w_H-c_H e$ and low type pooling gives $w_L$. The high type prefers separating when $w_H-c_H e\ge w_L$, and the low type does not mimic when $w_H-c_L e\le w_L$. Pooling gives both types the posterior expected wage $w_{\text{pool}}=p w_H+(1-p)w_L$ when no information is revealed. For equal priors and a low type that would earn $w_L$ from no signal, deterring mimicry requires $w_H-c_L e\le (w_H+w_L)/2$, which rearranges to $e\ge(w_H-w_L)/(2c_L)$.

## Worked example

Suppose high and low types are equally likely and produce 280 and 120. Low-type education costs $c_L=16$ per unit. A pooling wage is $(280+120)/2=200$. To prevent the low type from mimicking a separating education $e$, the condition is $280-16e\le200$, so $16e\ge80$ and $e\ge5$. If the high type has cost $c_H=8$ per unit, its separating payoff at $e=5$ is $280-40=240$, which exceeds the pooling wage 200, so both incentive constraints hold and separation is possible.

## Counterexample

Pooling cannot always be sustained merely by choosing off-path beliefs. If the high type can deviate to a different signal that reveals its type and yields a payoff above the pooling wage even after paying the education cost, and if the receiver's belief after that deviation must put probability one on the high type by the intuitive criterion, then pooling breaks down. Off-path beliefs must be consistent with sequential rationality, and refinements can eliminate pooling equilibria.

### Common mistake

Students often ignore the low type's incentive constraint when checking separation, or compute the pooling wage using equal weights even when the prior is unequal. Both types must satisfy their respective inequalities, and the prior probability must be used explicitly in the pooling wage.

## Related concepts

This lesson builds on Perfect Bayesian equilibrium and belief updating.
