# Minimal realizations and Kalman decomposition

A realization is minimal when no state is both uncontrollable and unobservable, so its dimension equals the degree of the transfer function after pole-zero cancellation. The Kalman decomposition organizes any realization into four invariant blocks depending on controllability and observability. Identifying hidden modes is essential for avoiding unnecessarily large controllers and for understanding internal stability versus input-output cancellation.

## Definition

A state-space realization $(A,B,C,D)$ of a transfer matrix is minimal when no input-output behavior can be realized with fewer states, equivalently when $(A,B)$ is controllable and $(A,C)$ is observable. The McMillan degree is the order of the minimal realization, equal to the denominator degree after cancelling common factors of numerator and denominator in scalar transfer functions. The Kalman decomposition applies a similarity transformation that separates the state space into four invariant parts: controllable and observable, controllable and unobservable, uncontrollable and observable and uncontrollable and unobservable. Only the controllable and observable block contributes to the transfer function; its dimension is the minimal order.

## Pole-zero cancellation and minimal order

For a scalar transfer function written in factored form with repeated factors, common numerator and denominator factors cancel before determining order. For example $H(s)=\frac{(s+a)^m}{(s+a)^k(s+b)^l}$ with $m<k$ and positive distinct $a,b$ reduces to denominator degree $(k-m)+l$. Each uncancelled denominator factor contributes one pole and hence one state to the minimal realization. Factors that cancel correspond to modes that are either uncontrollable, unobservable or both.

## Kalman decomposition blocks

The Kalman decomposition arranges the state into four subsystems: modes that are both controllable and observable, controllable only, observable only and neither. The controllable subspace has dimension equal to the rank of the controllability matrix, while the unobservable subspace has dimension $n$ minus the rank of the observability matrix. The transfer function has no poles or residues from the three nonminimal blocks, though internal stability still requires checking their dynamics.

## Diagonal modes and hidden states

For a diagonal realization with distinct eigenvalues, each mode $i$ is controllable when the corresponding input entry $b_i$ is nonzero and observable when the corresponding output entry $c_i$ is nonzero. The residue of mode $i$ in the transfer function is proportional to $b_ic_i$. A mode disappears from the input-output map if either entry is zero, so the minimal realization order counts indices for which both $b_i$ and $c_i$ are nonzero.

## Derivation

A similarity transformation can choose a basis adapted to the invariant subspaces of controllable and unobservable states. In that basis the matrices become block triangular or block diagonal and the transfer function $C(sI-A)^{-1}B$ selects only paths that start in the controllable part (to receive input) and reach the observable part (to produce output). Any common factor $(s+\lambda)^m$ cancelling from numerator and denominator removes an unobservable or uncontrollable mode at $-\lambda$, lowering minimal order by $m$. For diagonal systems the resolvent has entries $b_ic_i/(s-\lambda_i)$, making the visibility condition explicit.

## Worked example

For $H(s)=\frac{(s+2)^1}{(s+2)^3(s+5)^2}$, cancelling one factor of $(s+2)$ leaves a denominator of degree $(3-1)+2=4$, so the minimal realization order is 4. For a system with $n=7$ states and observability matrix rank $r=2$, the unobservable subspace has dimension $7-2=5$. For a diagonal four-mode realization with $B=[1,0,2,3]^T$ and $C=[4,5,0,2]$, modes one and four have both entries nonzero while modes two and three each have a zero entry, giving minimal order 2.

## Counterexample

The two-state realization $A=\operatorname{diag}(-1,-2)$, $B=[1,0]^T$, $C=[1,0]$ is not minimal even though both matrices are simple. Its transfer function is $H(s)=1/(s+1)$ because the mode at $-2$ has zero input and zero output coupling. The state dimension is two while the minimal order is one; ignoring the hidden mode overestimates the dynamic order and can hide an unstable internal mode that never appears in input-output tests.

### Common mistake

A common error is to equate state dimension with transfer-function order without checking pole-zero cancellation or both rank tests. Another is to assume a cancelled mode is harmless in every sense; a hidden unstable mode cancelled by an unobservable direction can still blow up internally and destroy a physical implementation. Always verify both controllability and observability and check internal stability separately.

## Related concepts

This lesson builds on Kalman controllability rank test and Gramian and Observability rank test and duality. It prepares State feedback and Ackermann pole placement, Luenberger state observers and estimation error and Output feedback and the separation principle.
