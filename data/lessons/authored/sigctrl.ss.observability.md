# Observability rank test and duality

Observability asks whether the internal state of a linear system can be reconstructed from a finite record of outputs. The observability matrix stacks the output and its derivatives or shifts to form an algebraic rank test. Duality relates observability of $(A,C)$ to controllability of $(A^T,C^T)$, so the two theories share all major formulas.

## Definition

A pair $(A,C)$ is observable when knowledge of the output $y(t)=Cx(t)$ plus input over a finite interval determines the initial state uniquely. The observability matrix is $O=\begin{pmatrix}C\\ CA\\ \vdots\\ CA^{n-1}\end{pmatrix}$ and the system is observable if and only if $\operatorname{rank}(O)=n$. The unobservable subspace is the nullspace of $O$. The dual system has state matrix $A^T$ and input matrix $C^T$, and observability of $(A,C)$ equals controllability of $(A^T,C^T)$. The observability Gramian $W_o=\int_0^{\infty}e^{A^Tt}C^TCe^{At}\,dt$ is positive definite exactly when the pair is observable for stable $A$ and solves $A^TW_o+W_oA+C^TC=0$.

## Observability matrix rank test

For two states with diagonal $A=\operatorname{diag}(\lambda_1,\lambda_2)$ and output row $C=[c_1,c_2]$, the observability matrix has rows $[c_1,c_2]$ and $[c_1\lambda_1,c_2\lambda_2]$. Its determinant is $c_1c_2(\lambda_2-\lambda_1)$. Both output weights must be nonzero to observe both modes when eigenvalues are distinct. For lower triangular matrices the determinant can be read from the two rows after multiplying $CA$.

## Observability Gramian and duality

For a stable scalar system $\dot{x}=-ax$ with measurement $y=cx$ and $a>0$, the observability Gramian is $W_o=\int_0^{\infty}e^{-a t}c^2e^{-a t}\,dt=c^2/(2a)$, the same formula as the controllability Gramian with $B$ replaced by $C$. More generally transposing $(A,C)$ turns the observability Gramian equation into the controllability equation of the dual pair. Stronger measurement gain improves observability and reduces the effect of initial state uncertainty.

## Unobservable modes and hidden states

A state direction is unobservable when it produces zero output for all time. For distinct-diagonal systems a mode is hidden exactly when its output weight is zero. The PBH observability test states that no nonzero right eigenvector $v$ of $A$ satisfies $Cv=0$. The dimension of the unobservable subspace equals $n-\operatorname{rank}(O)$ and these hidden directions do not appear in the input-output transfer function even though they may affect internal state evolution.

## Derivation

Differentiate the output successively: $y=Cx$, $\dot{y}=CAx$, and in general the $k$th derivative involves $CA^k$ for autonomous dynamics. The stacked matrix $O$ maps the initial state to the vector of output and its first $n-1$ derivatives; uniqueness of reconstruction requires $O$ to have trivial nullspace, hence full column rank $n$ by Cayley-Hamilton. Duality follows by replacing $(A,B)$ with $(A^T,C^T)$ in the controllability matrix: the transpose of the observability matrix is the controllability matrix of the dual pair, so ranks coincide. The Gramian equation follows from integrating the derivative of $e^{A^Tt}C^TCe^{At}$.

## Worked example

For $A=\operatorname{diag}(-1,-3)$ and $C=[2,4]$, the observability determinant is $2\times4\times(-3-(-1))=8(-2)=-16\neq0$, so the pair is observable. For $A=-4$ and $C=6$, the observability Gramian is $36/(2\times4)=4.50$. For $A=\begin{pmatrix}2&0\\3&-1\end{pmatrix}$ and $C=[1,2]$, the determinant of $[C;CA]$ is $q[p(b-a)-qc]$ with $p=1$, $q=2$, $a=2$, $b=-1$ and $c=3$, giving $2[1(-1-2)-2\times3]=2(-3-6)=-18$.

## Counterexample

Take $A=\operatorname{diag}(-1,-2)$ and $C=[1,0]$. The second state never appears in the output because $C[0,1]^T=0$ and $CA=[-1,0]$ also has zero second component. The observability matrix has rows $[1,0]$ and $[-1,0]$, rank one. The initial state $x(0)=[0,1]^T$ produces identically zero output for all time and cannot be reconstructed from measurements.

### Common mistake

Common errors are to use $C$ alone instead of stacking $CA,CA^2,\dots$ and to write $CA$ with the wrong multiplication order, which changes the rank test for non-diagonal systems. Another mistake is to forget the duality correspondence: observability of $(A,C)$ is controllability of $(A^T,C^T)$, not of $(A,C^T)$ or $(A^T,C)$.

## Related concepts

This lesson builds on Kalman controllability rank test and Gramian. It prepares Minimal realizations and Kalman decomposition, Luenberger state observers and estimation error and Output feedback and the separation principle.
