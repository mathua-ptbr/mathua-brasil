# Multiple-access channel capacity region

In a multiple-access channel two or more senders transmit simultaneously to a single receiver. Their signals interfere, so the achievable rate pairs satisfy individual bounds together with a sum-rate bound rather than forming a simple rectangle.

## Gaussian multiple-access channel model

A two-user Gaussian multiple-access channel in real discrete time has output $Y=X_1+X_2+Z$ where $Z\sim N(0,N)$ and user $i$ has average power constraint $P_i$. Each user chooses an independent message and codebook. The receiver observes the superposition plus noise and jointly decodes both messages. The capacity region in bits per real channel use is the set of nonnegative pairs $(R_1,R_2)$ satisfying
$$R_1\le \tfrac12\log_2\left(1+\frac{P_1}{N}\right),\qquad R_2\le\tfrac12\log_2\left(1+\frac{P_2}{N}\right),$$
$$R_1+R_2\le \tfrac12\log_2\left(1+\frac{P_1+P_2}{N}\right).$$
The region is a pentagon determined by these three inequalities and is convex.

## Capacity region and corner points

The sum capacity is attained on the slanted sum-rate boundary:
$$C_{\mathrm{sum}}=\tfrac12\log_2\left(1+\frac{P_1+P_2}{N}\right).$$
One corner point of this boundary is
$$R_1=\tfrac12\log_2\left(1+\frac{P_1}{N+P_2}\right),\qquad R_2=\tfrac12\log_2\left(1+\frac{P_2}{N}\right),$$
and the other is obtained by swapping the users. At the first corner user 2 is decoded while user 1 is treated as noise, and then user 1 is decoded after user 2 is subtracted. Every boundary point is a convex combination of these two corner points, since the sum-rate constraint is linear.

## Achievability: successive cancellation and time sharing

Achievability uses superposition of independent Gaussian codebooks. If user 1 is decoded last, the receiver first decodes user 2 treating user 1 as Gaussian noise, achieving $R_2\le\tfrac12\log_2(1+P_2/(N+P_1))$, then subtracts the decoded user 2 signal and decodes user 1 at rate $\tfrac12\log_2(1+P_1/N)$. Time sharing between the two corner points fills the straight sum-rate segment and covers the full pentagon. The converse uses the polymatroid inequalities from Fano's inequality and the entropy power inequality for Gaussian sums of independent powers.

## Derivation

For $Y=X_1+X_2+Z$ with $Z\sim N(0,N)$ and power constraints $P_1,P_2$, the polymatroid bounds from Fano's inequality and the entropy power inequality are
$$R_1\le\tfrac12\log_2(1+P_1/N),\quad R_2\le\tfrac12\log_2(1+P_2/N),\quad R_1+R_2\le\tfrac12\log_2(1+(P_1+P_2)/N).$$
Successive cancellation attains the corner where user 2 is decoded treating user 1 as noise and user 1 is decoded after subtraction; time sharing between the two corners fills the sum-rate edge.

## Worked example

Take two users with powers $P_1=4$, $P_2=1$ and noise variance $N=1$. The sum capacity is
$$C_{\mathrm{sum}}=\tfrac12\log_2(1+5)=\tfrac12\log_2 6=1.292481\text{ bits per use}.$$
The individual bounds are $R_1\le\tfrac12\log_2 5=1.160964$ and $R_2\le\tfrac12\log_2 2=0.5$. At the corner where user 2 is decoded last, $R_1=\tfrac12\log_2(1+4/(1+1))=\tfrac12\log_2 3=0.792481$ and $R_2=0.5$, whose sum is 1.292481. Swapping roles gives $R_1=1.160964$ and $R_2=\tfrac12\log_2(1+1/5)=0.131517$, again summing to 1.292481.

## Counterexample

Adding the single-user capacities overestimates the achievable sum rate. The individual maxima in the example are 1.160964 and 0.5 bits per use, with sum 1.660964 bits. The sum-rate bound is only 1.292481 bits per use, so simultaneously transmitting both users at their single-user rates is impossible because each user's signal acts as interference to the other. Treating the MAC as two independent point-to-point channels violates the sum-rate inequality.

### Common mistake

A common mistake is to assume that each user can independently achieve its single-user capacity regardless of the other user's power, or to use time sharing as the only way to share the channel. Successive interference cancellation with superposition achieves the entire pentagon without needing orthogonal time or frequency separation. Another error is to mix up which user is decoded first at a given corner point.

## Related concepts

This lesson builds on Gaussian channel capacity and Fano's inequality and connects to Slepian-Wolf distributed source coding and broadcast channels.
