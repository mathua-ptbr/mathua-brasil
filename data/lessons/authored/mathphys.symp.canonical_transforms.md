# Symplectomorphisms and generating functions

A change of phase-space coordinates preserves the form of Hamilton's equations for every Hamiltonian precisely when it is a symplectomorphism: a diffeomorphism pulling the symplectic form back to itself. Unlike general coordinate transformations on configuration space, symplectomorphisms mix positions and momenta freely while preserving symplectic areas and canonical Poisson brackets. Generating functions turn the nonlinear partial differential equations for a symplectomorphism into a single scalar potential whose mixed partial derivatives satisfy a nondegeneracy condition.

## Symplectic Jacobian condition and Sp(2n, R)

A smooth diffeomorphism $\Phi \colon (M_1, \omega_1) \to (M_2, \omega_2)$ is a symplectomorphism when $\Phi^{*}\omega_2 = \omega_1$. In Darboux coordinates on $\mathbb{R}^{2n}$ with symplectic matrix $J = \begin{pmatrix} 0 & I_n \\ -I_n & 0 \end{pmatrix}$, the Jacobian matrix $S = D\Phi(q, p)$ satisfies the symplectic group identity $S^{T} J S = J$ at every point. Taking determinants shows $(\det S)^2 = 1$; in fact every symplectic matrix satisfies $\det S = +1$ (proven via the Pfaffian of $\Phi^{*}\omega^n = \omega^n$), so symplectomorphisms are automatically orientation- and volume-preserving.

## Preservation of Poisson brackets and Hamilton's equations

If $\Phi$ is a symplectomorphism, then the pullback preserves Poisson brackets: $\{f \circ \Phi, g \circ \Phi\}_1 = \{f, g\}_2 \circ \Phi$. In canonical coordinates $(Q(q, p), P(q, p)) = \Phi(q, p)$, this condition is equivalent to the fundamental bracket relations $\{Q^i, Q^j\} = 0$, $\{P_i, P_j\} = 0$ and $\{Q^i, P_j\} = \delta^i_j$. Consequently, Hamilton's equations in the new coordinates retain their canonical structure with transformed Hamiltonian $\tilde{H} = H \circ \Phi^{-1}$.

## Generating functions of the four classical types

Because $\Phi^{*}\omega_0 = \omega_0$ means $d\bigl(\sum p_i\,dq^i - \sum P_i\,dQ^i\bigr) = 0$, the Poincare lemma locally gives a scalar generating function $F_1(q, Q)$ satisfying $\sum p_i\,dq^i - \sum P_i\,dQ^i = dF_1$, which yields $p_i = \partial F_1/\partial q^i$ and $P_i = -\partial F_1/\partial Q^i$ whenever $\det(\partial^2 F_1 / \partial q^i \partial Q^j) \neq 0$. Legendre transforms of $F_1$ produce the remaining three classical types: $F_2(q, P)$ with $p_i = \partial F_2/\partial q^i$ and $Q^i = \partial F_2/\partial P_i$, $F_3(p, Q)$ and $F_4(p, P)$. Geometrically, the graph of $\Phi$ is a Lagrangian submanifold of $(M_1 \times M_2, \pi_1^{*}\omega_1 - \pi_2^{*}\omega_2)$.

## Definition

Let $(M_1, \omega_1)$ and $(M_2, \omega_2)$ be symplectic manifolds. A diffeomorphism $\Phi \colon M_1 \to M_2$ is a **symplectomorphism** (or **canonical transformation**) if $\Phi^{*}\omega_2 = \omega_1$. On $\mathbb{R}^{2n}$ with $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$, a linear map $S \in \mathrm{GL}(2n, \mathbb{R})$ lies in the **symplectic group** $\mathrm{Sp}(2n, \mathbb{R})$ if $S^{T} J S = J$. A **type-2 generating function** $F_2(q, P)$ is a smooth scalar function with $\det(\partial^2 F_2/\partial q^i \partial P_j) \neq 0$ defining $(q, p) \mapsto (Q, P)$ implicitly via
$$p_i = \frac{\partial F_2}{\partial q^i}(q, P), \qquad Q^i = \frac{\partial F_2}{\partial P_i}(q, P).$$

## Theorem

Let $F_2(q, P)$ be a smooth function on an open subset of $\mathbb{R}^n \times \mathbb{R}^n$ whose mixed Hessian matrix $H_{ij} = \frac{\partial^2 F_2}{\partial q^i \partial P_j}$ is invertible at $(q_0, P_0)$. Then the equations $p_i = \partial F_2/\partial q^i$ and $Q^i = \partial F_2/\partial P_i$ locally define a symplectomorphism $\Phi(q, p) = (Q, P)$ satisfying $\sum_{i=1}^n dQ^i \wedge dP_i = \sum_{i=1}^n dq^i \wedge dp_i$.

## Proof

Consider the map $G(q, P) = (q, \nabla_q F_2(q, P))$. Its Jacobian matrix with respect to $(q, P)$ is block lower-triangular with identity block $I_n$ and lower-right block $H_{ij} = \partial^2 F_2/\partial q^i \partial P_j$. Because $\det H \neq 0$ at $(q_0, P_0)$, the inverse function theorem guarantees a smooth local inverse $(q, p) \mapsto (q, P(q, p))$. Substituting into $Q^i = \partial F_2/\partial P_i$ yields a smooth map $\Phi(q, p) = (Q(q, p), P(q, p))$.

Now compute the exterior derivative of the one-form $\eta = \sum_{i=1}^n p_i\,dq^i + \sum_{i=1}^n Q^i\,dP_i$. By the defining equations, $\eta = dF_2(q, P)$. Taking the exterior derivative gives
$$0 = d^2 F_2 = d\eta = \sum_{i=1}^{n} dp_i \wedge dq^i + \sum_{i=1}^{n} dQ^i \wedge dP_i.$$
Rearranging using $dp_i \wedge dq^i = -dq^i \wedge dp_i$ yields
$$\sum_{i=1}^{n} dQ^i \wedge dP_i = \sum_{i=1}^{n} dq^i \wedge dp_i,$$
so $\Phi^{*}\omega_0 = \omega_0$. Since $\Phi^{*}\omega_0^n = \omega_0^n \neq 0$, $D\Phi$ is invertible and $\Phi$ is a local symplectomorphism.

## Worked example

Consider the type-2 generating function on $\mathbb{R}^2$ given by $F_2(q, P) = 3qP + 2q^2 + 5P^2$. Its mixed second derivative is $\partial^2 F_2/\partial q \partial P = 3 \neq 0$, so the theorem applies globally. Computing the canonical relations:
$$p = \frac{\partial F_2}{\partial q} = 3P + 4q, \qquad Q = \frac{\partial F_2}{\partial P} = 3q + 10P.$$
Solving for $(Q, P)$ in terms of $(q, p)$ gives $P = \frac{1}{3}(p - 4q)$ and $Q = 3q + \frac{10}{3}(p - 4q) = -\frac{31}{3}q + \frac{10}{3}p$.
Checking the Jacobian determinant (equivalent to $S^T J S = J$ for $n = 1$):
$$\det D\Phi = \left(-\frac{31}{3}\right)\left(\frac{1}{3}\right) - \left(\frac{10}{3}\right)\left(-\frac{4}{3}\right) = \frac{-31 + 40}{9} = \frac{9}{9} = 1.$$
Evaluating at $(q, p) = (1, 10)$ yields $P = 2$ and $Q = 23$.

## Counterexample

Dropping the invertibility of the mixed Hessian breaks the theorem. Take $F_2(q, P) = q^2 + P^2$ on $\mathbb{R}^2$. Here $\partial^2 F_2/\partial q \partial P = 0$. The relations $p = 2q$ and $Q = 2P$ cannot be solved for $P$ as a function of $(q, p)$: instead they constrain $(q, p)$ to the line $p = 2q$ and leave $P$ undetermined, so no local map $(q, p) \mapsto (Q, P)$ exists. Similarly, for $n = 2$ the volume-preserving scaling $(Q^1, Q^2, P_1, P_2) = (2q^1, q^2/2, 2p_1, p_2/2)$ has $\det S = 1$, yet $\{Q^1, P_1\} = 4 \neq 1$, proving that $\det S = 1$ alone does not ensure symplecticity when $n \ge 2$.

### Common mistake

Students frequently check only $\det(D\Phi) = 1$ to claim a transformation in four-dimensional phase space is canonical. While $\mathrm{Sp}(2, \mathbb{R}) = \mathrm{SL}(2, \mathbb{R})$ in two dimensions, for $n \ge 2$ the symplectic group $\mathrm{Sp}(2n, \mathbb{R})$ has dimension $n(2n+1)$, which is strictly smaller than $\dim \mathrm{SL}(2n, \mathbb{R}) = 4n^2 - 1$; one must verify the full matrix identity $S^{T} J S = J$ or all canonical Poisson brackets.

## Related concepts

This lesson builds on Darboux's theorem and local canonical coordinates and Poisson brackets and Poisson manifolds. It provides the foundation for Lagrangian submanifolds and Hamilton-Jacobi geometry.
