# Degraded broadcast channels and superposition coding

A broadcast channel sends one signal from a single transmitter to several receivers with different channel qualities. In a degraded broadcast channel one receiver's observation is a degraded version of the other's, and superposition coding achieves the capacity tradeoff between the users.

## Broadcast channel and degraded order

In a two-receiver broadcast channel the transmitter sends a common input $X$ and receivers observe $Y_1$ and $Y_2$ through conditional laws $p(y_1,y_2\mid x)$. The channel is degraded when there is an ordering, say receiver 1 is stronger, such that $X-Y_1-Y_2$ forms a Markov chain. Equivalently receiver 1 can simulate receiver 2's observation through additional noiseless processing. In a degraded Gaussian broadcast channel the receivers see $Y_1=X+Z_1$ and $Y_2=X+Z_2$ with independent Gaussian noises satisfying $N_1<N_2$, so receiver 1 has the cleaner channel and receiver 2 is the weaker user.

## Superposition coding for degraded channels

In superposition coding the encoder splits its power into a private stream $X_1$ for the strong receiver and a common stream $X_2$ for the weak receiver: $X=X_1+X_2$ with powers $\alpha P$ and $(1-\alpha)P$ for a power fraction $\alpha\in[0,1]$. The weak receiver decodes $X_2$ treating $X_1$ as noise, achieving rate
$$R_2=\tfrac12\log_2\left(1+\frac{(1-\alpha)P}{N_2+\alpha P}\right).$$
The strong receiver cannot be better off by treating $X_1$ as noise forever: it first decodes $X_2$ using its cleaner channel, which gives a higher common rate $\tfrac12\log_2(1+(1-\alpha)P/(N_1+\alpha P))\ge R_2$, then subtracts $X_2$ and decodes its private stream at rate
$$R_1=\tfrac12\log_2\left(1+\frac{\alpha P}{N_1}\right).$$

## Capacity region and rate tradeoffs

For the degraded Gaussian broadcast channel the capacity region is the union over $\alpha\in[0,1]$ of the rate pairs $(R_1,R_2)$ given by these formulas, equivalently the convex hull of the tradeoff curve. Superposition coding achieves the boundary, and the converse uses the degraded Markov condition together with an auxiliary random variable representing the cloud center. Time sharing between single-user points lies strictly inside the region at intermediate rates, while superposition coding yields points above the time-sharing line. When $\alpha=0$ all power goes to the common stream and the strong user rate is zero. When $\alpha=1$ all power goes to the private strong stream and the weak user gets zero rate.

## Derivation

In a degraded Gaussian broadcast channel $X-Y_1-Y_2$ with noise variances $N_1<N_2$, split the transmit power as $X=X_1+X_2$ with powers $\alpha P$ and $(1-\alpha)P$. The weak receiver treats $X_1$ as noise and decodes $X_2$, giving $R_2=\tfrac12\log_2(1+(1-\alpha)P/(N_2+\alpha P))$. The strong receiver first decodes $X_2$ through its cleaner channel, subtracts it, and then decodes $X_1$ at rate $R_1=\tfrac12\log_2(1+\alpha P/N_1)$. Taking the union of these rate pairs over $\alpha\in[0,1]$ yields the capacity boundary.

## Worked example

Take a degraded Gaussian broadcast channel with noise variances $N_1=1$, $N_2=4$ and total power $P=4$, using a power split $\alpha=1/2$. The strong private rate is
$$R_1=\tfrac12\log_2\left(1+\frac{2}{1}\right)=\tfrac12\log_2 3=0.792481\text{ bits per use}.$$
The weak common rate is
$$R_2=\tfrac12\log_2\left(1+\frac{2}{4+2}\right)=\tfrac12\log_2\frac43=0.207519\text{ bits per use}.$$
Their sum is exactly 1.000000 bit per use, while the strong receiver's capability to decode the common stream is $\tfrac12\log_2(1+2/3)=0.368483$ bits, comfortably above $R_2$. With $\alpha=1$ the strong user alone would achieve $\tfrac12\log_2 5=1.160964$ bits and the weak user zero, so the power split trades some strong-user rate for weak-user service.

## Counterexample

Time sharing between the single-user extremes is not optimal at intermediate rates. At $\alpha=1$ the pair is $(1.160964,0)$ and at $\alpha=0$ it is $(0,0.5)$. A fifty-fifty time share gives $(0.580482,0.25)$. Superposition coding at $\alpha=0.5$ gives $(0.792481,0.207519)$, which has substantially higher strong-user rate and only slightly lower weak-user rate. The point $(0.792481,0.207519)$ lies above the line joining the single-user extremes, so restricting to orthogonal time sharing would miss achievable rate pairs.

### Common mistake

A common mistake is to treat the broadcast channel like two independent point-to-point links and sum two single-user capacities without a degraded interference term. Another error is to reverse the superposition order, assigning the private stream to the weak user and expecting the weak receiver to cancel it; only the stronger receiver has the signal quality to decode the common stream first and subtract it before decoding its own private stream.

## Related concepts

This lesson builds on multiple-access capacity, Gaussian channels and superposition coding and connects to physical-layer network coding and cellular downlink design.
