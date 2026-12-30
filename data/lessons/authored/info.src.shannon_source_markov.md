# Block source coding for Markov sources

For a stationary ergodic Markov source the entropy rate replaces the single-symbol entropy as the asymptotic compression limit. Block entropy is exactly additive for first-order chains after accounting for the stationary marginal and conditional entropy.

## Block entropy and rate of Markov sources

Let $\{X_n\}$ be a first-order stationary Markov chain with transition matrix $P$ and stationary distribution $\pi$. Its entropy rate is the conditional entropy of the next symbol given the current state:
$$H(\mathcal X)=H(X_2\mid X_1)=\sum_{i,j}\pi_i P_{ij}\log_2\frac1{P_{ij}}=\sum_i \pi_i H(P_{i\cdot}).$$
By the chain rule and stationarity the block entropy equals
$$H(X_1,\dots,X_n)=H(X_1)+(n-1)H(\mathcal X).$$
The first-symbol entropy is $H(\pi)$ while every subsequent conditional term equals the rate.

## Typical blocks and achievability

The Shannon-McMillan-Breiman theorem for stationary ergodic Markov sources states that $-\frac1n\log_2 p(X_1,\dots,X_n)\to H(\mathcal X)$ in probability. Thus about $2^{nH(\mathcal X)}$ typical blocks carry almost all probability for large $n$. Block coding across many symbols achieves expected length per symbol arbitrarily close to $H(\mathcal X)$, while any uniquely decodable code must be at least $H(\mathcal X)-\epsilon$ per symbol for large $n$.

## Conditional entropy from transition tables

From empirical pair counts $n_{ij}$ out of total $N$ observations the plug-in stationary estimate has row sums $n_{i\cdot}$ and joint entropy
$$\hat H(X_1,X_2)=\log_2 N-\frac1N\sum_{i,j}n_{ij}\log_2 n_{ij}.$$
The marginal entropy is $\hat H(X_1)=\log_2 N-\frac1N\sum_i n_{i\cdot}\log_2 n_{i\cdot}$, and the conditional entropy estimate is their difference $\hat H(X_2\mid X_1)=\hat H(X_1,X_2)-\hat H(X_1)$. This is the empirical rate used to design a block code for the observed chain.

## Derivation

For a stationary first-order Markov chain the chain rule gives $H(X_1,\dots,X_n)=H(X_1)+\sum_{i=2}^n H(X_i\mid X_1,\dots,X_{i-1})$. The Markov property reduces each conditional term to $H(X_i\mid X_{i-1})$, and stationarity makes every term equal to $H(X_2\mid X_1)$. Thus
$$H(X_1,\dots,X_n)=H(\pi)+(n-1)H(X_2\mid X_1).$$
Dividing by $n$ and letting $n\to\infty$ gives the entropy rate $H(X_2\mid X_1)=\sum_i\pi_i H(P_{i\cdot})$, which is the asymptotic compression limit per symbol.

## Worked example

Take a stationary binary Markov source that flips with probability $a=1/4$ from state 0 and with probability $b=1/2$ from state 1. Stationarity gives $\pi_0=b/(a+b)=2/3$ and $\pi_1=1/3$. Its entropy rate is
$$H(\mathcal X)=\tfrac23 h_2(1/4)+\tfrac13 h_2(1/2)=\tfrac23(0.811278)+\tfrac13(1)=0.874185\text{ bits per symbol}.$$
The first-symbol entropy is $H(\pi)=h_2(1/3)=0.918296$ bits, so a block of $n=10$ symbols has entropy $0.918296+9(0.874185)=8.785961$ bits. For a transition table with counts 4,2,1,1 out of 8 the joint entropy is 1.75 bits, the marginal entropy is $h_2(1/4)=0.811278$ bits and the conditional entropy is 0.938722 bits.

## Counterexample

Stationarity matters. Consider a mixture process that selects either the all-zero sequence or the all-one sequence with probability $1/2$ each. The marginal of every single symbol is uniform with entropy 1 bit, yet the conditional entropy rate is zero because the next symbol is determined by the past. This process is not ergodic and no stationary transition matrix with positive mixing captures it; quoting $H(X_1)=1$ bit per symbol as the compression rate overstates the rate by one full bit.

### Common mistake

A common mistake is to use the uniform average of transition-row entropies instead of the stationary-weighted average, which is wrong whenever the chain is asymmetric. Another error is to treat the block entropy as $n H(X_1)$ for a dependent Markov source, ignoring the difference between marginal entropy and entropy rate.

## Related concepts

This lesson builds on entropy rate, chain rules and Shannon source coding and connects to AEP and channel coding for correlated sources.
