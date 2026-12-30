# Matrix Lie groups

Matrix Lie groups are closed subgroups of general linear groups. They combine smooth manifold structure with group multiplication and their dimensions are computed from matrix constraints.

## Definition

A matrix Lie group is a closed subgroup $G\subseteq\mathrm{GL}(n,\mathbb R)$ or $\mathrm{GL}(n,\mathbb C)$ equipped with the subspace topology and smooth manifold structure. The standard examples are $\mathrm{GL}(n,\mathbb R)$, $\mathrm{SL}(n,\mathbb R)=\{A:\det A=1\}$, $\mathrm{O}(n)=\{A:A^TA=I\}$, $\mathrm{SO}(n)=\{A\in\mathrm{O}(n):\det A=1\}$, $\mathrm{U}(n)=\{A:A^*A=I\}$, $\mathrm{SU}(n)=\{A\in\mathrm{U}(n):\det A=1\}$ and the Heisenberg group of upper-triangular matrices with diagonal entries 1. Smoothness of multiplication and inversion holds because they are rational operations restricted to the closed subgroup.

## Theorem and proof

**Theorem.** Cartan's closed subgroup theorem: every closed subgroup $G\subseteq\mathrm{GL}(n,\mathbb R)$ is an embedded Lie subgroup. Its Lie algebra is
$$\mathfrak g=\{X\in M_n(\mathbb R):\exp(tX)\in G\text{ for all }t\in\mathbb R\},$$
a vector subspace closed under the matrix commutator. The dimensions are
$$\dim\mathrm{GL}(n,\mathbb R)=n^2,\quad \dim\mathrm{SL}(n,\mathbb R)=n^2-1,$$
$$\dim\mathrm{U}(n)=n^2,\quad \dim\mathrm{SU}(n)=n^2-1,\quad \dim\mathrm{SO}(n)=\dim\mathrm{O}(n)=\frac{n(n-1)}2.$$
The group $\mathrm{O}(n)$ has two connected components distinguished by the sign of the determinant, while $\mathrm{SO}(n)$ is the identity component.

**Proof sketch.** The proof applies the implicit function theorem to the defining matrix equations. For $\mathrm{SL}(n)$, the determinant is a submersion at the identity with derivative $\operatorname{tr}$ on matrix tangent spaces, so the level set $\det=1$ has dimension $n^2-1$. For $\mathrm{O}(n)$, the map $A\mapsto A^TA$ is a submersion near $I$ onto symmetric matrices, whose space has dimension $n(n+1)/2$; hence $\dim\mathrm{O}(n)=n^2-n(n+1)/2=n(n-1)/2$. The unitary group is the fixed set of conjugation and transpose in the complex setting and has real dimension $n^2$, with determinant level cutting one real dimension for $\mathrm{SU}(n)$. The Lie algebra is the tangent space at the identity; differentiating the defining equations shows it consists of traceless matrices for $\mathrm{SL}(n)$, skew-symmetric matrices for $\mathrm{SO}(n)$ and skew-Hermitian traceless matrices for $\mathrm{SU}(n)$, with the commutator preserving these conditions. The determinant is continuous and its nonzero values are $\mathbb R^\times$ in two components, and every orthogonal matrix with positive determinant is connected to the identity by a path of rotations.

## Worked example

For $n=3$, the dimension of $\mathrm{SO}(3)$ is
$$\frac{3\cdot2}{2}=3,$$
and the dimension of $\mathrm{SU}(3)$ is $3^2-1=8$. The group $\mathrm{SU}(2)\cong S^3$ has dimension 3 and is simply connected, while $\mathrm{SO}(3)\cong\mathbb{RP}^3$ has dimension 3 with fundamental group $\mathbb Z_2$. The center of $\mathrm{SU}(2)$ is $\{\pm I\}$ of order 2; for general $\mathrm{SU}(n)$ the center consists of scalar matrices $\lambda I$ with $\lambda^n=1$, an order-$n$ cyclic group.

## Counterexample

Take the dense subgroup $H=\{(\theta,\alpha\theta)\in T^2:\theta\in\mathbb R\}$ with $\alpha$ irrational. It is an abstract subgroup and is abstractly isomorphic to $\mathbb R$, but it is not closed in $T^2$: its closure is all of $T^2$. With the subspace topology it is not a Lie subgroup of $T^2$ in the closed-subgroup sense. The group $\mathrm{GL}(n,\mathbb Q)$ is another dense non-closed subgroup of $\mathrm{GL}(n,\mathbb R)$.

## Common misconceptions

Not every subgroup of a matrix group is a closed Lie subgroup with the subspace topology; closedness or properness is needed. Also, $\mathrm{O}(n)$ has dimension $n(n-1)/2$ per component, not $n^2$, and it has two connected components rather than one when $n\ge1$.

## Related concepts

Builds on group definitions, matrices and smooth atlases. It leads to abstract Lie groups, Lie algebras and the exponential map.
