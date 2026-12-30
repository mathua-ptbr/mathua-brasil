# Entropy rate of stationary stochastic processes

The entropy rate measures the average uncertainty per symbol in a long stationary sequence. For iid sources it is the single-symbol entropy while for Markov sources it is the stationary-weighted average of conditional row entropies.

## Entropy rate of a stationary process

For a stationary discrete-time stochastic process $\{X_n\}$ the entropy rate is
$$H(\mathcal X)=\lim_{n\to\infty}\frac1n H(X_1,\dots,X_n),$$
and by subadditivity the limit exists and equals $\lim_{n\to\infty}H(X_n\mid X^{n-1})$. Stationarity makes the conditional entropy nonincreasing in $n$ because conditioning on more past variables cannot increase entropy. For a finite-state process the rate lies between 0 and $\log_2|\mathcal X|$ bits per symbol.

## Entropy rate of iid and Markov sources

If the symbols are iid with distribution $p$ then $H(\mathcal X)=H(X_1)$ and for a uniform alphabet of size $K$ the rate is $\log_2 K$. For a first-order stationary Markov chain with transition matrix $P$ and stationary distribution $\pi$ the chain rule and stationarity give
$$H(\mathcal X)=\sum_i \pi_i H(P_{i\cdot}),$$
where $H(P_{i\cdot})$ is the entropy of row $i$. For a two-state chain with flip probabilities $a=P(1\mid 0)$ and $b=P(0\mid 1)$ stationarity gives $\pi_0=b/(a+b)$ and $\pi_1=a/(a+b)$.

## Block entropy and the chain rule limit

For any finite block the chain rule states $H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1})$. If every conditional term after the first equals $r$ bits and $H(X_1)=h_1$, this gives $H(X_1,\dots,X_n)=h_1+(n-1)r$. Dividing by $n$ and taking the limit recovers $H(\mathcal X)=r$. For a stationary Markov chain the conditional entropy of each new symbol given its immediate predecessor is already $r$, so notation should distinguish the single-symbol entropy $H(X_1)$ from the rate.

## Derivation

By the chain rule $H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1})$. For a stationary process the terms $H(X_n\mid X^{n-1})$ are nonincreasing in $n$ because conditioning on more past variables cannot increase entropy. Their Cesaro average therefore converges to $\lim_{n\to\infty}H(X_n\mid X^{n-1})$, which proves both the existence of the entropy rate and its equality with the block-entropy limit. For iid symbols every term is $H(X_1)$; for a stationary Markov chain it is $H(X_2\mid X_1)=\sum_i\pi_i H(P_{i\cdot})$.

## Worked example

Consider a stationary binary Markov chain with $P(1\mid 0)=1/4$ and $P(0\mid 1)=1/2$. The stationary probabilities solve $\pi_0=2\pi_1$ together with $\pi_0+\pi_1=1$, giving $\pi_0=2/3$ and $\pi_1=1/3$. The row entropies are $h_2(1/4)=0.811278$ and $h_2(1/2)=1$. The entropy rate is therefore
$$H(\mathcal X)=\tfrac23(0.811278)+\tfrac13(1)=0.540852+0.333333=0.874185\text{ bits per symbol}.$$
A uniform average of the two rows would give 0.905639 bits and would be wrong because the chain spends twice as much time in state 0.

## Counterexample

Entropy rate is not equal to the entropy of a single symbol. A deterministic two-state chain that always flips, so $a=b=1$, has stationary uniform marginals with $H(X_1)=1$ bit but conditional entropy $h_2(1)=0$, hence entropy rate 0. Conversely an iid source over the same states has rate 1 bit. Reporting $H(X_1)$ in place of the rate overstates the information per symbol.

### Common mistake

A common mistake is to average Markov row entropies with equal weights instead of the stationary distribution. Another error is to assume the entropy rate equals $H(X_n\mid X_{n-1})$ for every finite $n$ when the order of dependence is higher than one. For first-order stationary chains the equality holds while for higher-order sources the conditioning must include enough past symbols.

## Related concepts

This lesson builds on chain rules and stationary processes and leads to the asymptotic equipartition property, typical sets and source coding for Markov sources.
