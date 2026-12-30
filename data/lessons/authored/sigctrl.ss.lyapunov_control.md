# Lyapunov matrix equations for linear control stability

Lyapunov equations provide algebraic stability certificates for linear systems without computing eigenvalues directly. For a stable matrix $A$ and positive definite symmetric $Q$, the continuous equation $A^TP+PA=-Q$ has a unique positive definite solution $P$ that defines a quadratic Lyapunov function. The discrete counterpart uses $APA^T-P=-Q$ and stability of a scalar $a$ requires $|a|<1$.

## Definition

The continuous-time Lyapunov equation for a real square matrix $A$ is $A^TP+PA=-Q$, where $Q=Q^T$ is typically positive definite or positive semidefinite. If all eigenvalues of $A$ lie in the open left half-plane and $Q>0$, there is a unique symmetric solution $P>0$. Conversely, existence of a symmetric $P>0$ solving the equation with $Q>0$ certifies that $A$ is Hurwitz. The discrete-time Lyapunov equation is $APA^T-P=-Q$; a matrix $A$ is Schur stable, meaning all eigenvalues lie inside the unit disk, if and only if there exists $P>0$ with $Q>0$. The scalar continuous solution is $P=q/(2a)$ for $A=-a$; the scalar discrete solution is $P=q/(1-a^2)$ for $|a|<1$.

## Continuous scalar and diagonal Lyapunov solutions

For scalar $A=-a$ with $a>0$ and $Q=q>0$, the equation becomes $-2aP=-q$, so $P=q/(2a)>0$. For diagonal $A=\operatorname{diag}(-a,-b)$ and diagonal $Q=\operatorname{diag}(q_1,q_2)$, the equation decouples into $P_{11}=q_1/(2a)$ and $P_{22}=q_2/(2b)$, and the trace of $P$ is their sum. If $a$ or $b$ is negative, the corresponding diagonal solution becomes negative, revealing instability even if the other mode is stable.

## Discrete Lyapunov equation

For scalar $A=a$ and $Q=q>0$, the discrete equation $a^2P-P=-q$ gives $P=q/(1-a^2)$. This is positive exactly when $|a|<1$, matching Schur stability. If $|a|>1$ the algebraic solution is negative; if $|a|=1$ the denominator vanishes and no finite solution exists for $q>0$. The trace or quadratic form $x^TPx$ serves as a Lyapunov function whose value decreases at each step by $x^TQx$.

## Stability certificates from positive definite solutions

Define $V(x)=x^TPx$ with $P=P^T>0$. Along trajectories $\dot{x}=Ax$, $\dot{V}=x^T(A^TP+PA)x=-x^TQx<0$ for nonzero $x$ whenever $Q>0$. This Rayleigh quotient condition proves asymptotic stability of the origin. In discrete time $V(x[k+1])-V(x[k])=-x[k]^TQx[k]<0$ using the discrete equation. The equations also connect to controllability and observability Gramians with $Q=BB^T$ or $Q=C^TC$.

## Derivation

For $\dot{x}=Ax$, differentiate $V=x^TPx$ along trajectories to obtain $\dot{V}=x^T(A^TP+PA)x$. If $A^TP+PA=-Q$ with $P>0$ and $Q>0$, then $V$ is positive definite and strictly decreasing, so every trajectory converges to the origin. Conversely, if $A$ is Hurwitz, $P=\int_0^{\infty}e^{A^Tt}Qe^{At}\,dt$ converges and satisfies the Lyapunov equation by integration by parts. The discrete proof replaces derivatives by differences and uses the telescoping sum $P=\sum_{k=0}^{\infty}(A^T)^kQ A^k$ when $A$ is Schur stable.

## Worked example

For $A=-5$ and $Q=20$, the continuous solution is $P=20/(2\times5)=2.00$. For diagonal $A=\operatorname{diag}(-2,-4)$ with $Q=\operatorname{diag}(8,12)$, the diagonal entries are $P_{11}=8/4=2$ and $P_{22}=12/8=1.5$, so the trace is 3.50. For discrete scalar $A=0.6$ and $Q=16$, $P=16/(1-0.36)=16/0.64=25.00$.

## Counterexample

Solving the continuous Lyapunov equation does not by itself imply stability if the resulting $P$ is not positive definite. For $A=1$ and $Q=1$, the equation $2P=-1$ gives $P=-0.5$, which is negative, and the system $\dot{x}=x$ is unstable. Similarly for discrete $A=1.2$ and $Q=1$, $P=1/(1-1.44)\approx-2.27$ is negative and the sequence grows. The positive definiteness of $P$ with positive definite $Q$ is the essential certificate.

### Common mistake

A common error is to accept any symmetric solution of the Lyapunov equation without checking $P>0$ and $Q>0$. Another is to use the continuous equation for a discrete model or to forget the transpose on $A$ in one term, which changes the matrix equation entirely. Finally, note that a scalar solution with $a=0$ in the continuous equation gives zero $P$ only if $q=0$; for $q>0$ it signals a nondecaying mode rather than a stable one.

## Related concepts

This lesson builds on State-space models and matrix exponential response, Lyapunov stability theory and Kalman controllability rank test and Gramian. It prepares Kalman-Bucy filtering, LQG and H-infinity robustness and State feedback and Ackermann pole placement.
