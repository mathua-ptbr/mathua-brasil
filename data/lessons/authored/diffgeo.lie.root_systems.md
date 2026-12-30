# Root systems and Cartan matrices

Root systems encode the structure of complex semisimple Lie algebras through the eigenvalues of a Cartan subalgebra. Cartan matrices and Dynkin diagrams classify the finite irreducible root systems.

## Definition

Let $\mathfrak g$ be a finite-dimensional complex semisimple Lie algebra. A Cartan subalgebra $\mathfrak h$ is a maximal abelian subalgebra consisting of semisimple elements and equal to its own normalizer. For $\alpha\in\mathfrak h^*$ define the root space
$$\mathfrak g_\alpha=\{X\in\mathfrak g:[H,X]=\alpha(H)X\text{ for all }H\in\mathfrak h\}.$$
The roots $\Phi=\{\alpha\ne0:\mathfrak g_\alpha\ne0\}$ form a finite root system in $\mathfrak h^*$: it spans $\mathfrak h^*$, is invariant under reflections $s_\alpha(\beta)=\beta-\frac{2\langle\beta,\alpha\rangle}{\langle\alpha,\alpha\rangle}\alpha$, and satisfies $\frac{2\langle\beta,\alpha\rangle}{\langle\alpha,\alpha\rangle}\in\mathbb Z$. Choose simple roots $\alpha_1,\dots,\alpha_r$ with $r=\dim\mathfrak h$. The Cartan matrix is
$$A_{ij}=\frac{2\langle\alpha_i,\alpha_j\rangle}{\langle\alpha_j,\alpha_j\rangle}$$
(in a standard column convention), with diagonal entries 2, nonpositive off-diagonal integers and $A_{ij}A_{ji}\in\{0,1,2,3\}$ for simple roots.

## Theorem and proof

**Theorem.** Root space decomposition: for a complex semisimple Lie algebra,
$$\mathfrak g=\mathfrak h\oplus\bigoplus_{\alpha\in\Phi}\mathfrak g_\alpha,$$
each root space $\mathfrak g_\alpha$ is one-dimensional and $\dim\mathfrak g=\operatorname{rank}\mathfrak g+|\Phi|$. The finite irreducible reduced root systems are classified by the Dynkin diagrams/types
$A_n$ ($n\ge1$), $B_n$ ($n\ge2$), $C_n$ ($n\ge2$), $D_n$ ($n\ge4$), $E_6,E_7,E_8,F_4,G_2$.
The root counts include $|\Phi(A_n)|=n(n+1)$, $|\Phi(B_n)|=2n^2$, $|\Phi(C_n)|=2n^2$ and $|\Phi(D_n)|=2n(n-1)$. The Cartan matrix of a rank-$r$ simple Lie algebra is an $r\times r$ integer matrix, and $\mathfrak h$ is abelian so all Cartan matrices commute with the root decomposition; in particular $\mathfrak{sl}(n+1,\mathbb C)$ has type $A_n$ and $\dim\mathfrak{sl}(n+1,\mathbb C)=(n+1)^2-1=r+|\Phi|=n+n(n+1)$.

**Proof sketch.** The existence of a Cartan subalgebra follows from the structure theory of complex semisimple Lie algebras via the adjoint representation and primary decomposition; since $\mathfrak h$ acts semisimply on $\mathfrak g$, $\mathfrak g$ is the direct sum of the zero weight space $\mathfrak h$ and the weight spaces $\mathfrak g_\alpha$. The Killing form restricted to $\mathfrak h$ is nondegenerate, so it identifies $\mathfrak h^*$ with $\mathfrak h$ and provides the inner product on roots. The representation theory of $\mathfrak{sl}(2,\mathbb C)$ applied to each root string shows that each $\mathfrak g_\alpha$ is one-dimensional, that $2\alpha/\langle\alpha,\alpha\rangle$ defines a coroot, and that the reflections $s_\alpha$ map roots to roots with integer Cartan integers. Irreducibility of the root system corresponds to a connected Dynkin diagram, and the classification of connected Dynkin diagrams follows from the finite reflection group constraints on the Gram matrix of simple roots; computing the positive roots for each classical family gives the stated counts $n(n+1)$ for $A_n$ and $2n^2$ for $B_n$.

## Worked example

The type $A_2$ root system corresponds to $\mathfrak{sl}(3,\mathbb C)$. Its rank is 2, and the number of roots is
$$|\Phi|=2(2+1)=6.$$
The dimension is $\operatorname{rank}+|\Phi|=2+6=8=3^2-1$. The simple roots give the Cartan matrix
$$\begin{pmatrix}2&-1\\-1&2\end{pmatrix},$$
whose determinant is $4-1=3$. For type $B_3$ the root count is $2\cdot3^2=18$, so the corresponding simple Lie algebra has dimension $3+18=21=\dim\mathfrak{so}(7,\mathbb C)$. The Cartan matrix of a rank-4 simple Lie algebra has $4^2=16$ entries.

## Counterexample

The symmetric integer matrix
$$\begin{pmatrix}2&-2\\-2&2\end{pmatrix}$$
has diagonal entries 2 and nonpositive off-diagonal entries, and its determinant is zero, so it is a Cartan matrix of affine type $A_1^{(1)}$, not of a finite-dimensional semisimple Lie algebra. Similarly an arbitrary integer matrix with diagonal 2 need not satisfy the root system constraints: a matrix with off-diagonal product greater than 3 does not come from a finite root system. Thus checking the diagonal only is insufficient.

## Common misconceptions

Cartan matrices need not be symmetric: types $B_n$ and $C_n$ have non-symmetric Cartan matrices, and the classification uses symmetrized Cartan matrices and Dynkin diagrams. Also, rank and dimension differ: the dimension of a semisimple Lie algebra is rank plus the number of roots, not twice the rank or the number of positive roots.

## Related concepts

Builds on the Killing form, adjoint representation and eigenvalues. It leads to representation theory of semisimple Lie algebras, the Weyl group and the classification of compact Lie groups.
