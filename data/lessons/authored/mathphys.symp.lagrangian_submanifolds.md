# Lagrangian submanifolds and Hamilton-Jacobi geometry

Among all submanifolds of a $2n$-dimensional symplectic manifold, the maximal ones on which the symplectic form vanishes identically have dimension exactly $n$ and are called Lagrangian submanifolds. They unify apparently separate objects across classical mechanics and semiclassical physics: zero sections and cotangent fibers of $T^{*}Q$, graphs of exact one-forms $dS$, graphs of symplectomorphisms in product spaces and invariant tori of integrable systems. In Hamilton-Jacobi theory, solving $H(q, \partial S/\partial q) = E$ geometrically means finding a Lagrangian submanifold $\Lambda = \operatorname{graph}(dS)$ that lies inside the energy hypersurface $H^{-1}(E)$.

## Symplectic complements and isotropic subspaces

Let $(V, \omega)$ be a $2n$-dimensional symplectic vector space and $W \subset V$ a linear subspace. Its **symplectic orthogonal complement** is $W^{\omega} = \{v \in V : \omega(v, w) = 0 \text{ for all } w \in W\}$. Because $\omega$ is nondegenerate, the dimension identity $\dim W + \dim W^{\omega} = 2n$ holds, although $W \cap W^{\omega}$ need not be trivial. A subspace is **isotropic** when $W \subset W^{\omega}$ (forcing $\dim W \le n$), **coisotropic** when $W^{\omega} \subset W$ ($\dim W \ge n$) and **Lagrangian** when $W = W^{\omega}$ (forcing $\dim W = n$).

## Graphs of closed one-forms in cotangent bundles

On the cotangent bundle $T^{*}Q$ with tautological one-form $\theta = \sum_{i=1}^n p_i\,dq^i$ and $\omega = -d\theta$, any smooth one-form $\alpha \in \Omega^1(Q)$ defines a section $\sigma_\alpha \colon Q \to T^{*}Q$ whose image is an $n$-dimensional submanifold $\Lambda_\alpha = \sigma_\alpha(Q)$. By the defining property of the tautological one-form, $\sigma_\alpha^{*}\theta = \alpha$, so $\sigma_\alpha^{*}\omega = -d(\sigma_\alpha^{*}\theta) = -d\alpha$. Thus $\Lambda_\alpha$ is a Lagrangian submanifold if and only if $d\alpha = 0$; locally, $\alpha = dS$ for a generating function $S(q)$ on $Q$.

## Geometric Hamilton-Jacobi equation

Suppose $\Lambda = \operatorname{graph}(dS) \subset T^{*}Q$ lies inside a regular level set $H^{-1}(E)$ of a Hamiltonian $H$. Because $dH$ vanishes on $T\Lambda$ and $\Lambda$ is Lagrangian, the Hamiltonian vector field $X_H$ is automatically tangent to $\Lambda$: for every $v \in T_x\Lambda$, $\omega(X_H, v) = dH(v) = 0$, so $X_H \in (T_x\Lambda)^{\omega} = T_x\Lambda$. Therefore Hamilton's flow preserves $\Lambda$ and projects down to integral curves on $Q$ solving $\dot{q}^i = \frac{\partial H}{\partial p_i}(q, \nabla S(q))$, reducing the $2n$-dimensional phase-space ODE to an $n$-dimensional first-order ODE on configuration space.

## Definition

Let $(M, \omega)$ be a $2n$-dimensional symplectic manifold. An immersed submanifold $i \colon L \hookrightarrow M$ is **isotropic** if $i^{*}\omega = 0$ and **Lagrangian** if $i^{*}\omega = 0$ and $\dim L = n$. Equivalently, at every $x \in L$, the tangent space $T_x L$ equals its symplectic complement $(T_x L)^{\omega}$ inside $(T_x M, \omega_x)$.

## Theorem

Let $Q$ be a smooth $n$-dimensional manifold with canonical symplectic cotangent bundle $(T^{*}Q, \omega = -d\theta)$.
1. For any smooth one-form $\alpha \in \Omega^1(Q)$, the graph $\Lambda_\alpha = \{(q, \alpha_q) : q \in Q\}$ is Lagrangian in $T^{*}Q$ if and only if $d\alpha = 0$.
2. If a Lagrangian submanifold $L \subset T^{*}Q$ is contained in a level set $H^{-1}(E)$ of $H \in C^{\infty}(T^{*}Q)$, then the Hamiltonian vector field $X_H$ is tangent to $L$ at every point of $L$.

## Proof

For (1), let $\sigma_\alpha \colon Q \to T^{*}Q$ be the section $q \mapsto (q, \alpha_q)$, which is an embedding onto $\Lambda_\alpha$ with $\dim \Lambda_\alpha = \dim Q = n$. By definition of the tautological one-form $\theta$, for any $v \in T_q Q$ we have $(\sigma_\alpha^{*}\theta)_q(v) = \theta_{\sigma_\alpha(q)}(d\sigma_\alpha(v)) = \alpha_q(d\pi(d\sigma_\alpha(v))) = \alpha_q(v)$ because $\pi \circ \sigma_\alpha = \mathrm{id}_Q$. Taking the exterior derivative yields
$$\sigma_\alpha^{*}\omega = \sigma_\alpha^{*}(-d\theta) = -d(\sigma_\alpha^{*}\theta) = -d\alpha.$$
Therefore $\sigma_\alpha^{*}\omega = 0$ if and only if $d\alpha = 0$.

For (2), take any $x \in L$ and any $v \in T_x L$. Since $L \subset H^{-1}(E)$, the function $H$ is constant along $L$, so $dH_x(v) = 0$. By the definition of $X_H$, $\omega_x(X_H(x), v) = dH_x(v) = 0$ for every $v \in T_x L$. Hence $X_H(x) \in (T_x L)^{\omega}$. Because $L$ is Lagrangian, $(T_x L)^{\omega} = T_x L$, so $X_H(x) \in T_x L$.

## Worked example

Consider $T^{*}\mathbb{R}^2 \cong \mathbb{R}^4$ with $\omega = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ and the one-form $\alpha = (3(q^1)^2 + 2q^2)\,dq^1 + (2q^1 + 5)\,dq^2$. Checking closedness:
$$d\alpha = \left(\frac{\partial(2q^1 + 5)}{\partial q^1} - \frac{\partial(3(q^1)^2 + 2q^2)}{\partial q^2}\right) dq^1 \wedge dq^2 = (2 - 2)\,dq^1 \wedge dq^2 = 0.$$
Hence $\Lambda_\alpha$ is Lagrangian with potential $S(q^1, q^2) = (q^1)^3 + 2q^1 q^2 + 5q^2$. At $(q^1, q^2) = (2, 1)$, the point on $\Lambda_\alpha$ has momentum $p = (14, 9)$ and tangent basis vectors $u_1 = (1, 0, 12, 2)$ and $u_2 = (0, 1, 2, 0)$ in $(q^1, q^2, p_1, p_2)$ order. Checking $\omega(u_1, u_2) = (1\cdot 2 - 12\cdot 0) + (0\cdot 0 - 2\cdot 1) = 2 - 2 = 0$ confirms isotropy.

## Counterexample

If $L$ is isotropic of dimension strictly less than $n$ (not Lagrangian), statement (2) fails: $X_H$ need not be tangent to $L$ even when $L \subset H^{-1}(E)$. In $T^{*}\mathbb{R}^2$ with $H = \frac{1}{2}(p_1^2 + p_2^2)$, take the one-dimensional isotropic curve $L = \{(q^1, 0, 0, 1) : q^1 \in \mathbb{R}\} \subset H^{-1}(1/2)$. Its tangent space is spanned by $\partial_{q^1}$ and $i^{*}\omega = 0$, yet along $L$ we have $X_H = p_1\partial_{q^1} + p_2\partial_{q^2} = \partial_{q^2} \notin T L$. Similarly, for the non-closed one-form $\beta = q^2\,dq^1$ on $\mathbb{R}^2$, $d\beta = -dq^1 \wedge dq^2 \neq 0$, so $\Lambda_\beta = \{(q^1, q^2, q^2, 0)\}$ is two-dimensional yet fails to be Lagrangian because $\sigma_\beta^{*}\omega = dq^1 \wedge dq^2 \neq 0$.

### Common mistake

Learners often think every Lagrangian submanifold of $T^{*}Q$ is globally a graph $p = dS(q)$ over configuration space $Q$. Even for the one-dimensional harmonic oscillator, the energy ellipse $p^2 + q^2 = 2E$ is a compact Lagrangian submanifold of $T^{*}\mathbb{R}$ that fails to project diffeomorphically onto $Q$ at the turning points $p = 0$, where caustic singularities occur and the graph representation breaks into two branches.

## Related concepts

This lesson builds on Symplectomorphisms and generating functions. It provides a geometric framework for Hamilton-Jacobi theory and semiclassical quantization.
