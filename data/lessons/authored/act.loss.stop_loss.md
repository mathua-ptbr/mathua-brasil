# Aggregate stop-loss reinsurance and heavy tails

Aggregate stop-loss reinsurance protects an insurer when total annual claims exceed an aggregate attachment. Unlike per-loss excess of loss, stop-loss is concerned with the variability of the aggregate sum, not individual large claims. The stop-loss transform $\mathrm{E}[(S-A)_+]$ is linked to the mean and limited expected value of $S$ and is also the basis for TVaR and heavier-tail risk analysis.

## Aggregate stop-loss recovery for exponential aggregate

For aggregate loss $S$ and attachment $A\ge0$, the stop-loss payment is $(S-A)_+=\max(S-A,0)$ and the stop-loss premium is $\mathrm{E}[(S-A)_+]$. If $S$ is exponential with mean $\mu$, the memoryless property gives $\mathrm{E}[(S-A)_+]=\mu e^{-A/\mu}$. With $\mu=500{,}000$ and $A=100{,}000$, the expected recovery is $500{,}000e^{-0.2}=409{,}365.31$. The exponential aggregate is illustrative of a tractable light-tailed case; real aggregate claim distributions can have much heavier upper tails and larger stop-loss values.

## Limited expected value from a stop-loss premium

The stop-loss identity relates the premium to the limited expected value: $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$. Thus if the ground-up expected aggregate loss is $E[S]=500{,}000$ and the stop-loss premium at attachment $A$ is $80{,}000$, the limited expected value is $500{,}000-80{,}000=420{,}000$. This identity is exact for any nonnegative or integrable loss distribution and does not require an exponential shape; it forms the basis for building stop-loss tables from limited expected values.

## Stop-loss recovery on a two-point aggregate loss

For a two-point aggregate loss that equals 0 with probability $p_0$ and $L$ with probability $1-p_0$, and an attachment $A$ with $0<A<L$, the stop-loss payment is zero in the first state and $L-A$ in the second state. Hence $\mathrm{E}[(S-A)_+]=(1-p_0)(L-A)$. With $p_0=0.30$, $L=100{,}000$ and $A=20{,}000$, the expected recovery is $0.70(80{,}000)=56{,}000$. This simple discrete example shows how stop-loss depends on the upper tail probability and the amount of loss above attachment.

## Definition and notation

For an aggregate loss random variable $S$ and attachment $A\ge0$, the stop-loss payment is $Y=(S-A)_+=\max(S-A,0)$ and the stop-loss premium is $\mathrm{E}[(S-A)_+]$. The stop-loss identity is $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$, where $\mathrm{E}[S\wedge A]$ is the limited expected value at $A$. For exponential $S$ with mean $\mu>0$, $\mathrm{E}[(S-A)_+]=\mu e^{-A/\mu}$. For $S=0$ with probability $p_0$ and $S=L$ with probability $1-p_0$, the premium is $(1-p_0)(L-A)$ when $0<A<L$. The identities require finite expectations or truncated expectations.

## Assumptions and scope

- The treaty responds to aggregate annual losses above attachment $A$, with no per-loss limit unless a separate aggregate limit is specified.
- $S$ is a nonnegative integrable random variable; exponential and two-point distributions are specific illustrative models with positive parameters.
- The attachment $A$ is deterministic and known in advance, and no reinstatement premium or aggregate limit modifies the basic payment function.
- Limited expected value $\mathrm{E}[S\wedge A]$ exists whenever $\mathrm{E}[S]$ is finite, since $0\le S\wedge A\le S$.

## Derivation

Pointwise for any nonnegative $s$, $s=(s\wedge A)+(s-A)_+$, because when $s\le A$ the second term is zero and when $s>A$ the first term is $A$ and the second is $s-A$, summing to $s$. Taking expectations gives $\mathrm{E}[S]=\mathrm{E}[S\wedge A]+\mathrm{E}[(S-A)_+]$, which rearranges to the stop-loss identity. For exponential $S$ with mean $\mu$, $\mathrm{E}[(S-A)_+]=\int_A^\infty(s-A)\mu^{-1}e^{-s/\mu}\,ds=\mu e^{-A/\mu}$ by the memoryless property. For the two-point distribution, conditioning on the two outcomes gives $p_0\max(0-A,0)+(1-p_0)\max(L-A,0)=(1-p_0)(L-A)$ when $0<A<L$.

## Worked example

Take exponential aggregate loss with mean $\mu=500{,}000$ and attachment $A=100{,}000$. Expected stop-loss recovery is $500{,}000e^{-100000/500000}=500{,}000(0.818731)=409{,}365.31$. If instead the ground-up mean is $E[S]=500{,}000$ and the stop-loss premium at attachment $A$ is $80{,}000$, the limited expected value at $A$ is $E[S\wedge A]=500{,}000-80{,}000=420{,}000$. For a two-point aggregate loss with $p_0=0.30$, $L=100{,}000$ and attachment $A=20{,}000$, expected recovery is $(1-0.30)(100{,}000-20{,}000)=0.70(80{,}000)=56{,}000$. As a check, if $A=0$ the two-point formula gives $0.70(100{,}000)=70{,}000$, matching the mean minus the zero state.

## Counterexample

The exponential stop-loss formula is highly sensitive to the tail assumption and is not a safe default for heavy-tailed aggregate losses. If $S$ follows a Pareto distribution with tail index $\alpha$ close to one, the stop-loss premium $\mathrm{E}[(S-A)_+]$ can be much larger than the exponential formula with the same mean, and for infinite-mean tails the stop-loss premium is infinite for every entry age. Another failure is to use the identity $\mathrm{E}[(S-A)_+]=\mathrm{E}[S]-\mathrm{E}[S\wedge A]$ when $\mathrm{E}[S]$ is infinite; both sides can be infinite or undefined and subtraction is not valid. Finally, applying a per-loss XL formula to an aggregate stop-loss treaty ignores the sum and understates variance effects when many moderate claims occur.

## Common mistake

A common error is to use $\mathrm{E}[S]-A$ for stop-loss premium without capping at zero, which can produce a negative premium whenever $A>\mathrm{E}[S]$. Another mistake is to mix the two-point formula with an attachment above $L$: when $A\ge L$ the payment is zero, not $(1-p_0)(L-A)$ which would be negative. In the identity, learners sometimes subtract limited expected value from the wrong side or use $\mathrm{E}[S\wedge A]$ as the stop-loss payment itself; the stop-loss payment is the difference between the mean and the limited expected value. Finally, treating the exponential mean $\mu$ as the variance or substituting $\mu^2$ into the formula changes the result by a factor of the scale.

## Related concepts

This lesson builds on Quota-share and excess-of-loss reinsurance and Ab0 class and Panjer recursion for aggregate claims. It supports later risk aggregation and capital applications in the domain.
