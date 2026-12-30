# Parallel Gaussian channels and water-filling

A parallel Gaussian channel consists of several independent AWGN subchannels that share a total transmit power budget. Optimal allocation is not equal sharing but water-filling, which gives more power to quieter subchannels until active modes share a common water level.

## Parallel Gaussian channels and total power constraint

Consider $m$ independent real Gaussian subchannels $Y_i=X_i+Z_i$ with $Z_i\sim N(0,N_i)$ and average power constraint $\sum_{i=1}^m \mathbb E[X_i^2]\le P$, with $P_i\ge 0$ and $\sum_i P_i\le P$. The capacity is the sum of per-subchannel capacities:
$$C=\max_{P_i\ge0,\ \sum P_i\le P}\sum_{i=1}^m \frac12\log_2\left(1+\frac{P_i}{N_i}\right).$$
This follows because the subchannels are independent and Gaussian inputs maximize each term given its allocated power. The optimization is a concave resource allocation over a simplex.

## Water-filling allocation

The Lagrange multiplier condition for an active channel $P_i>0$ requires the marginal gain to be constant:
$$\frac{1}{N_i+P_i}=\nu^{-1},\qquad P_i=(\nu-N_i)^+,$$
where $\nu$ is the water level chosen so that $\sum_i(\nu-N_i)^+=P$. Channels with noise variance $N_i\ge\nu$ receive zero power and are turned off. For two active channels the closed form is
$$\nu=\frac{P+N_1+N_2}{2},\qquad P_1=\frac{P+N_2-N_1}{2},\qquad P_2=\frac{P+N_1-N_2}{2}.$$
Both are active exactly when $P>|N_1-N_2|$.

## Capacity of parallel channels

Once the water-filling powers are known the capacity is the sum $C=\sum_{i:P_i>0}\frac12\log_2(1+P_i/N_i)$. Equal noise variances make water-filling reduce to uniform power allocation $P_i=P/m$. Unequal noise variances make the quiet channels receive more power because their marginal capacity per unit power is larger. The same convex optimization structure recurs for frequency-selective channels, MIMO eigenmodes and colored noise subchannels.

## Derivation

For independent real subchannels $Y_i=X_i+Z_i$ with $Z_i\sim N(0,N_i)$ and $\sum_i\mathbb E[X_i^2]\le P$, capacity is bounded by $\sum_i I(X_i;Y_i)\le\sum_i\tfrac12\log_2(1+P_i/N_i)$. Maximizing subject to $P_i\ge0$ and $\sum_i P_i\le P$ gives the Lagrange multiplier condition
$$\frac{1}{N_i+P_i}=\frac1\nu,\qquad P_i=(\nu-N_i)^+,$$
where $\nu$ satisfies $\sum_i(\nu-N_i)^+=P$. Any subchannel with $N_i\ge\nu$ receives no power, and the two-channel closed form follows by solving the sum constraint.

## Worked example

Take two parallel real Gaussian channels with noise variances $N_1=1$ and $N_2=4$ and total power $P=6$. Since $P>|N_1-N_2|=3$ both channels are active and
$$\nu=\frac{6+1+4}{2}=5.5,\quad P_1=\frac{6+4-1}{2}=4.5,\quad P_2=\frac{6+1-4}{2}=1.5.$$
The capacity is
$$C=\tfrac12\log_2\left(1+\frac{4.5}{1}\right)+\tfrac12\log_2\left(1+\frac{1.5}{4}\right)=\tfrac12\log_2 5.5+\tfrac12\log_2 1.375=1.459432\text{ bits per use}.$$
Equal power allocation $P_1=P_2=3$ instead gives $\tfrac12\log_2 4+\tfrac12\log_2 1.75=1.403678$ bits, strictly lower than water-filling.

## Counterexample

Equal power allocation is not generally capacity-achieving. With the same noises $N_1=1$, $N_2=4$ and power 6, equal powers give capacity 1.403678 bits per use while water-filling gives 1.459432 bits. The difference is 0.055754 bits per use, obtained by moving power from the noisier second channel to the quieter first channel. Conversely pouring all power into one channel also loses because diminishing returns limit its logarithmic capacity.

### Common mistake

A common mistake is to use water-filling without the positive part $(\nu-N_i)^+$, assigning negative power to noisy channels when the closed form is negative. Another error is to maximize sum of powers rather than use total power constraint equality; unused power never helps so the constraint is tight, but a channel can still receive zero via the positive part.

## Related concepts

This lesson builds on AWGN capacity and convex optimization and leads to colored Gaussian noise, MIMO channels and practical OFDM power loading.
