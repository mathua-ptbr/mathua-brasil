# Killing form and semisimple Lie algebras

The Killing form is the trace of the product of adjoint maps. It is an invariant symmetric bilinear form whose nondegeneracy detects semisimplicity by Cartan's criterion.

## Definition

Let $\mathfrak g$ be a finite-dimensional Lie algebra over a field of characteristic zero. The Killing form is the symmetric bilinear form
$$B(X,Y)=\operatorname{tr}(\operatorname{ad}_X\circ\operatorname{ad}_Y).$$
It is invariant under the adjoint action: $B([X,Y],Z)=B(X,[Y,Z])$ for all $X,Y,Z\in\mathfrak g$. In a basis $\{e_i\}$ one forms the Gram matrix $B_{ij}=B(e_i,e_j)$. For a compact real form such as $\mathfrak{su}(n)$ the Killing form is negative definite; for $\mathfrak{sl}(n,\mathbb R)$ in the standard trace form it has signature with positive and negative directions. For $\mathfrak{sl}(2,\mathbb R)$ one has
$$B(X,Y)=4\operatorname{tr}(XY),$$
while for $\mathfrak{su}(n)$ the fundamental trace relation is $B(X,Y)=2n\operatorname{tr}(XY)$ with the skew-Hermitian convention.

## Theorem and proof

**Theorem.** Cartan's criterion for semisimplicity: a finite-dimensional Lie algebra $\mathfrak g$ over a field of characteristic zero is semisimple, meaning it has no nonzero solvable ideal, if and only if its Killing form $B$ is nondegenerate. For a finite-dimensional Lie algebra of dimension $n$ with Killing radical of dimension $r$, the rank of the Killing form is $n-r$. An abelian Lie algebra has $B=0$ and is not semisimple when its dimension is positive. For $\mathfrak{sl}(2,\mathbb R)$ with basis $H=\operatorname{diag}(1,-1)$, $E,F$, the Killing form has matrix entries $B(H,H)=8$, $B(E,F)=4=B(F,E)$ and other entries zero, with determinant $-128\ne0$, witnessing semisimplicity.

**Proof sketch.** Invariance follows from the trace identity $\operatorname{tr}(ABC)=\operatorname{tr}(BCA)$ applied to the Jacobi identity for $\operatorname{ad}$: $\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y]$, so shifting the commutator inside the trace moves it to the other argument. Symmetry follows by cyclicity of the trace. For the radical statement, the derived series of the radical is a solvable ideal; the trace form of a solvable ideal is nilpotent in an appropriate basis by Lie's theorem on triangularization over an algebraic closure, so its radical lies in the radical of $B$. Conversely if the radical of $B$ is nonzero, let $I$ be the largest ideal isotropic for the invariance property; then $I$ is solvable by Cartan's other criterion, so $\mathfrak g$ is not semisimple. In the basis $(H,E,F)$ of $\mathfrak{sl}(2,\mathbb R)$, direct matrix commutation gives $\operatorname{ad}_H$ diagonal with entries $0,2,-2$, while $\operatorname{ad}_E$ and $\operatorname{ad}_F$ are nilpotent elementary matrices; computing traces of products yields $B(H,H)=8$, $B(E,F)=4$ and determinant $-128$.

## Worked example

In $\mathfrak{sl}(2,\mathbb R)$ let $H_a=\operatorname{diag}(a,-a)$. Then $H_a^2=\operatorname{diag}(a^2,a^2)$ has trace $2a^2$, so
$$B(H_a,H_a)=4\operatorname{tr}(H_a^2)=4\cdot2a^2=8a^2.$$
For $a=3$ this is $8\cdot9=72$. For $\mathfrak{su}(3)$ the coefficient $2n$ gives $2\cdot3=6$ in $B(X,Y)=6\operatorname{tr}(XY)$. If a 5-dimensional Lie algebra has Killing radical of dimension 2, the rank of its Killing form is $5-2=3$.

## Counterexample

The Heisenberg Lie algebra of dimension $2k+1$ is nilpotent and has Killing form identically zero: every $\operatorname{ad}_X$ is nilpotent, and the trace of a product of nilpotent operators in a suitable basis vanishes. Hence its Killing form is completely degenerate even though the algebra is nonabelian, so nondegeneracy cannot be replaced by merely checking that the bracket is nonzero. The abelian Lie algebra $\mathbb R^n$ likewise has zero Killing form.

## Common misconceptions

A nondegenerate Killing form is equivalent to semisimplicity over characteristic zero, not to simplicity; a direct sum of simple Lie algebras is semisimple with nondegenerate Killing form. Also, the Killing form need not be positive definite on a real Lie algebra; compact real forms have negative definite Killing form while noncompact real forms have indefinite signature.

## Related concepts

Builds on the adjoint representation and Lie algebras. It leads to Cartan's criteria, root space decompositions and the classification of semisimple Lie algebras.
