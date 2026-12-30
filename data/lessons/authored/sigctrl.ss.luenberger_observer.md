# Luenberger state observers and estimation error

A Luenberger observer estimates the internal state by combining a plant model with a correction proportional to the output prediction error. The estimation error obeys an autonomous linear equation whose eigenvalues are placed by the observer gain. Observer design is dual to state-feedback pole placement and requires observability of the plant.

## Definition

For a plant $\dot{x}=Ax+Bu$, $y=Cx$, a full-order Luenberger observer is $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})=(A-LC)\hat{x}+Bu+Ly$. Define estimation error $e=x-\hat{x}$. Subtracting the observer equation from the plant equation gives $\dot{e}=(A-LC)e$. The observer is stable when all eigenvalues of $A-LC$ lie in the open left half-plane, and these eigenvalues can be placed arbitrarily if and only if $(A,C)$ is observable. For scalar $\dot{x}=-ax+bu$ and $y=cx$, placing the error pole at $-p$ requires $l=(p-a)/c$. For the companion pair $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$ and $C=[1,0]$ with $L=[l_1,l_2]^T$, desired error poles $-p_1,-p_2$ give $l_1=p_1+p_2-a_1$ and $l_2=p_1p_2-a_0-l_1a_1$.

## Error dynamics and scalar observer gain

Subtracting $\dot{\hat{x}}$ from $\dot{x}$ cancels the known input term $Bu$ and leaves $\dot{e}=Ae-LC e=(A-LC)e$. In the scalar case the error rate is $-(a+lc)$. Requiring the error pole at $s=-p$ gives $a+lc=p$ and hence $l=(p-a)/c$. A positive observer gain makes the estimate converge to the true state exponentially when $p>0$, and the correction gain is limited by measurement noise when made very large.

## Estimation error decay

With stable error dynamics the estimation error decays as $e(t)=e^{-\lambda t}e(0)$ in the scalar case with $\lambda=a+lc>0$. At time $T$ its magnitude is $|e(0)|e^{-\lambda T}$. The time constant of convergence is $1/\lambda$; doubling the decay rate roughly halves the time to reach a given error fraction. A faster observer tracks the state sooner but passes more measurement noise into the estimate.

## Companion observer gain matching

For $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$, $C=[1,0]$ and $L=[l_1,l_2]^T$, the matrix $A-LC$ is $\begin{pmatrix}-l_1&1\\-a_0-l_2&-a_1\end{pmatrix}$. Its characteristic polynomial is $s^2+(a_1+l_1)s+l_1a_1+a_0+l_2$. Matching to $(s+p_1)(s+p_2)=s^2+(p_1+p_2)s+p_1p_2$ gives $l_1=p_1+p_2-a_1$ and then $l_2=p_1p_2-a_0-l_1a_1$. Notice that $l_1$ feeds into the second gain through the cross term $l_1a_1$.

## Derivation

The observer error dynamics follow by linearity: $\dot{e}=(A-LC)e$ with no input term. Taking Laplace transforms or determinants yields the error characteristic polynomial $\det(sI-(A-LC))$. In scalar form this is $s+(a+lc)$, giving the placement equation. For the companion pair, substituting $A$, $C$ and $L$ into $A-LC$ gives the matrix above; expanding its determinant gives the polynomial whose coefficients match desired values. This is the dual of controller pole placement with the substitution $A\to A^T$, $B\to C^T$ and $K\to L^T$.

## Worked example

For the scalar plant $\dot{x}=-3x+bu$ with measurement $y=2x$, placing the observer error pole at $s=-9$ requires $3+2l=9$, so $l=(9-3)/2=3.00$. If the initial estimation error has magnitude 20 and decay rate 2 per second, then at $T=2$ s the error magnitude is $20e^{-4}\approx0.37$. For the companion plant with $a_0=2$, $a_1=1$ and desired observer poles at $-3$ and $-5$, $l_1=3+5-1=7$ and $l_2=3\times5-2-7\times1=15-2-7=6$.

## Counterexample

An unobservable mode cannot be moved by an observer gain. Let $A=\operatorname{diag}(-1,-2)$, $C=[1,0]$ and any $L=[l_1,l_2]^T$. Then $A-LC=\begin{pmatrix}-1-l_1&0\\-l_2&-2\end{pmatrix}$, which remains triangular with diagonal entry $-2$ independent of $L$. The estimation-error pole at $-2$ never moves, so choosing $l_1$ to make the first error decay fast leaves the second state error decaying at its fixed slow rate.

### Common mistake

Frequent mistakes include writing the observer update with $A+LC$ instead of $A-LC$, which turns negative feedback correction into positive feedback, and forgetting the $CA$ products in the observability check. Another error is to choose observer poles much faster than controller poles without considering measurement noise amplification and large transient peaking when the estimate is initialized incorrectly.

## Related concepts

This lesson builds on Observability rank test and duality and State feedback and Ackermann pole placement. It prepares Output feedback and the separation principle and Kalman-Bucy filtering, LQG and H-infinity robustness.
