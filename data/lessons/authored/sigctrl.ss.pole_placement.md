# State feedback and Ackermann pole placement

State feedback replaces open-loop dynamics $A$ by $A-BK$ and can assign closed-loop eigenvalues when the plant is controllable. In companion coordinates the gain components match desired characteristic polynomial coefficients directly. Ackermann's formula generalizes this matching to arbitrary controllable realizations.

## Definition

For $\dot{x}=Ax+Bu$ with full state feedback $u=-Kx+r$, the closed-loop state matrix is $A-BK$. Pole placement is possible for arbitrary real or complex-conjugate desired eigenvalues if and only if the pair $(A,B)$ is controllable. For a desired monic characteristic polynomial $\phi(s)=s^n+d_{n-1}s^{n-1}+\cdots+d_0$, Ackermann's formula gives $K=[0,\cdots,0,1]W_c^{-1}\phi(A)$ where $W_c=[B,AB,\dots,A^{n-1}B]$. For scalar $\dot{x}=-ax+bu$, placing the pole at $s=-p$ requires $k=(p-a)/b$. For a controllable companion pair with characteristic polynomial $s^2+a_1s+a_0$, desired poles at $-p_1$ and $-p_2$ give $k_1=p_1p_2-a_0$ and $k_2=p_1+p_2-a_1$.

## Scalar proportional state feedback gain

With $\dot{x}=-ax+bu$ and $u=-kx$, the closed-loop equation is $\dot{x}=-(a+bk)x$. Matching the desired decay rate $p$ requires $a+bk=p$, so $k=(p-a)/b$. A zero input gain $b$ makes placement impossible unless the desired pole already equals the open-loop pole. Positive $k$ increases decay when $a$ and $b$ have the same sign; negative $k$ reduces decay or destabilizes if the sign is chosen without checking controllability.

## Companion form coordinate matching

For $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$ and $B=[0,1]^T$, applying $u=-k_1x_1-k_2x_2$ changes the last row to $[-a_0-k_1,-a_1-k_2]$. The closed-loop characteristic polynomial is $s^2+(a_1+k_2)s+(a_0+k_1)$. Matching to the desired polynomial $(s+p_1)(s+p_2)=s^2+(p_1+p_2)s+p_1p_2$ yields $k_1=p_1p_2-a_0$ and $k_2=p_1+p_2-a_1$. Each gain controls one coefficient directly in this canonical frame.

## Ackermann formula and placement limits

For a general controllable single-input realization, Ackermann's formula $K=[0,\cdots,0,1]W_c^{-1}\phi(A)$ produces the unique gain achieving the desired characteristic polynomial. The formula requires the inverse of the controllability matrix, which exists only for controllable pairs. Very large gains may place poles far left but also amplify measurement noise, saturate actuators and make the closed loop sensitive to model errors, so pole locations must balance speed against control authority.

## Derivation

The closed-loop characteristic polynomial is $\det(sI-(A-BK))$. Substituting the companion form makes $A-BK$ companion with last row coefficients shifted by the gains, so polynomial comparison gives $k_1$ and $k_2$ immediately. For a general pair, the Cayley-Hamilton theorem allows writing $\phi(A)=A^n+d_{n-1}A^{n-1}+\cdots+d_0I$ as a linear combination of columns of the controllability matrix and powers of $A$ beyond $n-1$. Solving for the row vector that shifts these combinations gives Ackermann's formula; controllability ensures $W_c$ is invertible.

## Worked example

For a scalar plant $\dot{x}=-2x+4u$ with feedback $u=-kx$, placing the closed-loop pole at $s=-10$ requires $-(2+4k)=-10$, so $k=(10-2)/4=2.00$. For the companion pair with $A=\begin{pmatrix}0&1\\-3&-2\end{pmatrix}$ and desired poles at $-2$ and $-5$, the gains are $k_1=2\times5-3=7$ and $k_2=2+5-2=5$, giving characteristic polynomial $s^2+7s+10$.

## Counterexample

Pole placement cannot move an uncontrollable mode. Take $A=\operatorname{diag}(-1,-2)$ and $B=[1,0]^T$ with feedback $K=[k_1,k_2]$. Then $A-BK=\begin{pmatrix}-1-k_1&-k_2\\0&-2\end{pmatrix}$, which remains upper triangular with diagonal entry $-2$ regardless of the gains. The closed-loop pole at $-2$ is fixed forever, so asking for both poles at $-10$ has no solution even though the scalar gain formula might appear to allow arbitrary numbers.

### Common mistake

A common mistake is to use Ackermann's formula on an uncontrollable or barely controllable pair without checking the rank of $W_c$, producing huge or undefined gains. Another is to confuse $u=-Kx$ with $u=+Kx$, which changes the characteristic polynomial sign from $A-BK$ to $A+BK$. Finally, very fast desired poles are not automatically better: they demand high control effort and can amplify unmodeled dynamics.

## Related concepts

This lesson builds on Kalman controllability rank test and Gramian and Similarity transforms and controllable canonical forms. It prepares Luenberger state observers and estimation error, Output feedback and the separation principle and Kalman-Bucy filtering, LQG and H-infinity robustness.
