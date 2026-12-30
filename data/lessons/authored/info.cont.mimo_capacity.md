# Multi-antenna MIMO Gaussian channels

A multiple-input multiple-output Gaussian channel uses antenna arrays at transmitter and receiver to create several parallel spatial modes. Singular value decomposition converts the matrix channel into independent eigenchannels whose capacities add subject to a shared power budget.

## MIMO channel model and SVD decomposition

A memoryless MIMO channel with $N_t$ transmit and $N_r$ receive antennas has the real or complex linear model $\mathbf y=\mathbf H\mathbf x+\mathbf z$ where $\mathbf H$ is $N_r\times N_t$ and the noise vector has i.i.d. Gaussian entries with variance $N$ per entry. The input covariance $\mathbf Q=\mathbb E[\mathbf x\mathbf x^{\mathsf T}]$ satisfies $\mathrm{tr}(\mathbf Q)\le P$. Writing the singular value decomposition $\mathbf H=\mathbf U\mathbf\Sigma\mathbf V^{\mathsf T}$ with singular values $\sigma_1\ge\dots\ge\sigma_r\ge0$ and $r=\min(N_t,N_r)$ yields $r$ parallel Gaussian modes with channel gains $\lambda_i=\sigma_i^2$. Transmit precoding along the right singular vectors and receive combining along the left singular vectors diagonalize the channel.

## Capacity with channel state information at receiver

With perfect channel knowledge at the receiver the capacity in bits per real channel use is
$$C=\max_{P_i\ge0,\ \sum P_i\le P}\sum_{i=1}^r \frac12\log_2\left(1+\frac{\lambda_i P_i}{N}\right).$$
Water-filling applies across spatial modes with effective noise variances $N/\lambda_i$: $P_i=(\nu-N/\lambda_i)^+$ and $\sum_i P_i=P$. If all singular values are equal and $P_i=P/r$ the capacity reduces to
$$C=\frac r2\log_2\left(1+\frac{\lambda P}{rN}\right).$$
Thus $r$ equal-gain modes multiply the capacity by $r$ at low SNR but the log also includes the $1/r$ power split.

## Beamforming, multiplexing and rank limits

A rank-one channel has only one nonzero singular value, so all power goes into a single spatial mode and the capacity is $\frac12\log_2(1+\lambda P/N)$. This is beamforming: array gain improves the SNR of one stream but no spatial multiplexing occurs. When multiple singular values are large, transmitting several streams yields multiplexing gain and capacity grows like $r\log_2(\mathrm{SNR})$ at high SNR. The maximum number of parallel streams is the rank $r\le\min(N_t,N_r)$ and is further limited by how many singular values exceed the water-filling threshold.

## Derivation

The singular value decomposition $\mathbf H=\mathbf U\mathbf\Sigma\mathbf V^{\mathsf T}$ transforms $\mathbf y=\mathbf H\mathbf x+\mathbf z$ into $r=\min(N_t,N_r)$ independent real modes with channel gains $\lambda_i=\sigma_i^2$ and noise variance $N$. With powers $P_i\ge0$ and $\sum_i P_i\le P$ the capacity is
$$C=\max\sum_{i=1}^r\tfrac12\log_2\left(1+\frac{\lambda_i P_i}{N}\right).$$
The Lagrange multiplier condition gives $1/(N/\lambda_i+P_i)=1/\nu$, hence $P_i=(\nu-N/\lambda_i)^+$. Equal gains with $P_i=P/r$ reduce this to $C=\frac r2\log_2(1+\lambda P/(rN))$.

## Worked example

Take a rank-one MIMO channel with channel gain $g=4$, transmit power $P=2$ and noise variance $N=1$ in the real model. Capacity is
$$C=\tfrac12\log_2\left(1+\frac{gP}{N}\right)=\tfrac12\log_2(1+8)=\tfrac12\log_2 9=1.584963\text{ bits per use}.$$
Now take $r=2$ equal eigenmodes each with gain $\lambda=2$, total power $P=4$ and noise $N=1$. Equal power split gives $P_1=P_2=2$ and capacity
$$C=2\cdot\tfrac12\log_2\left(1+\frac{2\cdot2}{1}\right)=\log_2 5=2.321928\text{ bits per use}.$$
A $4\times4$ antenna array with uncorrelated equal gains of rank 4 has at most four parallel spatial streams because $\min(4,4)=4$.

## Counterexample

Array size alone does not guarantee proportional capacity gain. If the physical channel has rank one because all propagation paths are collinear, the second and further singular values are zero. Adding a second receive antenna without a second independent singular value cannot carry a second stream even though $N_r=2$. The capacity remains $\frac12\log_2(1+\lambda_{\max}P/N)$, which grows logarithmically in SNR rather than having the multiplexing factor two.

### Common mistake

A common mistake is to multiply the SISO capacity by $\min(N_t,N_r)$ regardless of the singular values or power split. Another error is to forget the factor $1/r$ when total power is divided equally across $r$ modes, or to apply the real factor $1/2$ to a complex baseband model where each complex use already combines two real dimensions.

## Related concepts

This lesson builds on parallel Gaussian channels and singular value decomposition and connects to beamforming and spatial multiplexing in wireless systems.
