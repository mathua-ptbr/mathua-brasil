# Kalman controllability rank test and Gramian

Controllability asks whether state feedback can drive every state mode to any desired value in finite time. The Kalman controllability matrix gives an algebraic rank test, while the controllability Gramian quantifies the minimum input energy required. For stable systems the infinite-horizon Gramian solves a Lyapunov equation.

## Definition

A continuous-time state-space pair $(A,B)$ is controllable when for any initial state $x_0$, target state $x_1$ and finite time $T>0$ there exists an input $u(t)$ on $[0,T]$ steering the state from $x_0$ to $x_1$. The Kalman controllability matrix is $W_c=[B,AB,\dots,A^{n-1}B]$ and $(A,B)$ is controllable if and only if $\operatorname{rank}(W_c)=n$. Equivalently the PBH test requires that no nonzero left eigenvector $w^T$ of $A$ satisfy $w^TB=0$. The finite-horizon controllability Gramian is $W_c(T)=\int_0^T e^{A\tau}BB^Te^{A^T\tau}\,d\tau$, which is positive definite exactly when the pair is controllable, and the infinite-horizon Gramian for stable $A$ solves $AW_c+W_cA^T+BB^T=0$.

## Kalman controllability matrix rank test

For two states the controllability matrix has two block columns $B$ and $AB$. For diagonal $A=\operatorname{diag}(\lambda_1,\lambda_2)$ and $B=[b_1,b_2]^T$ with distinct eigenvalues, the determinant of $[B,AB]$ is $b_1b_2(\lambda_2-\lambda_1)$. A zero input component or repeated eigenvalue makes the determinant vanish, alerting the designer to a missing control direction. For upper triangular matrices the determinant formula can be computed directly from the two columns.

## Controllability Gramian and control energy

For a stable scalar system $\dot{x}=-ax+bu$ with $a>0$, the infinite-horizon Gramian is $W_c=\int_0^{\infty}e^{-a\tau}b^2e^{-a\tau}\,d\tau=b^2/(2a)$. The minimum energy to steer from zero to unit state is $1/W_c$, so larger input gain raises controllability and reduces required energy. When $b=0$ the Gramian is zero and the state cannot be influenced at all.

## PBH eigenvector test and mode loss

The PBH test connects controllability to mode visibility from the input. A left eigenvector $w^T$ with $w^TA=\lambda w^T$ and $w^TB=0$ defines a mode that cannot be excited by any input combination. For distinct-diagonal systems each coordinate is a mode, so the mode is controllable exactly when its input entry is nonzero. Repeated eigenvalues require checking the rank of $[\lambda I-A,\,B]$ rather than a single eigenvector list.

## Derivation

The controllability matrix criterion follows from the Cayley-Hamilton theorem: every power $A^k$ for $k\ge n$ is a linear combination of $I,A,\dots,A^{n-1}$, so the reachable subspace from inputs is spanned by the columns of $W_c$. Full rank $n$ means the reachable subspace is the whole state space. The Gramian integral explicitly constructs the minimum norm input that reaches a target at time $T$; positive definiteness follows because $v^TW_c(T)v=0$ implies $B^Te^{A^Tt}v=0$ for all $t$, which removes the component along $v$ from the reachable subspace. For stable $A$, differentiating $e^{At}BB^Te^{A^Tt}$ and integrating from zero to infinity gives the Lyapunov equation.

## Worked example

For $A=\operatorname{diag}(-1,-3)$ and $B=[2,4]^T$, the controllability determinant is $2\times4\times(-3-(-1))=8\times(-2)=-16\neq0$, so the pair is controllable. For $A=-4$ and $B=6$, the scalar Gramian is $36/(2\times4)=4.50$. For the upper triangular system $A=\begin{pmatrix}2&3\\0&-1\end{pmatrix}$ and $B=[1,2]^T$, the controllability determinant is $p(b-a-cp)$ with $p=2$, giving $2(-1-2-3\times2)=2(-9)=-18$.

## Counterexample

The diagonal pair $A=\operatorname{diag}(-1,-2)$ and $B=[1,0]^T$ fails controllability even though $B$ is nonzero and $A$ is stable. The mode associated with eigenvalue $-2$ has left eigenvector $w^T=[0,1]$ satisfying $w^TA=-2w^T$ and $w^TB=0$, so it cannot be excited by the input. The controllability matrix has columns $[1,0]^T$ and $[-1,0]^T$, whose rank is one rather than two.

### Common mistake

Frequent errors include building the controllability matrix up to $A^nB$ instead of $A^{n-1}B$ and checking only the column rank of $B$ rather than all reachable directions. Another mistake is to treat a nonzero determinant as controllable rather than nonzero in absolute terms, or to apply the simple eigenvector PBH form to repeated eigenvalues without checking the rank of $[\lambda I-A,\,B]$.

## Related concepts

This lesson builds on State-space models and matrix exponential response, Similarity transforms and controllable canonical forms and Lyapunov matrix equations for linear control stability. It prepares Observability rank test and duality, State feedback and Ackermann pole placement and Luenberger state observers and estimation error.
