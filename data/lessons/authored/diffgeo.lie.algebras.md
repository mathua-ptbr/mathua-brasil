# Lie algebras and Lie bracket

A Lie algebra is a vector space with a bracket that measures noncommutativity. The Jacobi identity replaces associativity, and matrix commutators provide the main examples.

## Definition

A Lie algebra over a field $\mathbb F$ (here $\mathbb F=\mathbb R$ or $\mathbb C$) is a vector space $\mathfrak g$ with a bilinear map $[\cdot,\cdot]:\mathfrak g\times\mathfrak g\to\mathfrak g$ such that
$$[X,X]=0\quad\text{and}\quad[X,[Y,Z]]+[Y,[Z,X]]+[Z,[X,Y]]=0$$
for all $X,Y,Z\in\mathfrak g$. Alternation implies $[X,Y]=-[Y,X]$ in characteristic not two. A Lie subalgebra is a subspace closed under the bracket; an ideal is a subspace $I$ with $[X,Y]\in I$ for $X\in\mathfrak g$ and $Y\in I$; the center is $\{X:[X,Y]=0\text{ for all }Y\}$. The derived algebra is $[\mathfrak g,\mathfrak g]=\operatorname{span}\{[X,Y]\}$. Matrix groups have Lie algebras
$$\mathfrak{gl}(n,\mathbb R)=M_n(\mathbb R),\quad \mathfrak{sl}(n,\mathbb R)=\{X:\operatorname{tr}X=0\},$$
$$\mathfrak{so}(n)=\{X:X^T=-X\},\quad \mathfrak{su}(n)=\{X:X^*=-X,\ \operatorname{tr}X=0\},$$
with the commutator bracket $[X,Y]=XY-YX$. The Heisenberg Lie algebra of dimension $2k+1$ has basis $X_i,Y_i,Z$ with $[X_i,Y_i]=Z$ and all other brackets zero.

## Theorem and proof

**Theorem.** Each matrix group example above is a Lie algebra with its matrix commutator. Their dimensions are $\dim\mathfrak{so}(n)=n(n-1)/2$, $\dim\mathfrak{su}(n)=n^2-1$, $\dim\mathfrak{sl}(n,\mathbb R)=n^2-1$ and the Heisenberg algebra has dimension $2k+1$. For every $X$, the adjoint map $\operatorname{ad}_X(Y)=[X,Y]$ is a derivation of the Lie bracket, $\operatorname{ad}_X([Y,Z])=[\operatorname{ad}_XY,Z]+[Y,\operatorname{ad}_XZ]$. A Lie algebra is abelian if and only if its bracket vanishes identically; then its center is the whole algebra.

**Proof sketch.** Skew-symmetric matrices satisfy $\operatorname{tr}([X,Y])=0$ in any associative algebra, and the commutator preserves the conditions $X^T=-X$ or $X^*=-X$: for skew matrices, $[X,Y]^T=(XY-YX)^T=Y^TX^T-X^TY^T=Y(-X)-(-X)Y=-XY+YX=-[X,Y]$. The trace condition for $\mathfrak{sl}$ and $\mathfrak{su}$ is preserved because $\operatorname{tr}(XY-YX)=0$. The dimension of $\mathfrak{so}(n)$ is the number of strict upper-triangular entries, $n(n-1)/2$; for $\mathfrak{su}(n)$ a skew-Hermitian matrix has $n^2$ real parameters and the trace condition removes one, giving $n^2-1$. The Heisenberg basis has $k$ pairs plus $Z$, giving $2k+1$, and any bracket of two generators gives a central multiple of $Z$. The derivation property of $\operatorname{ad}_X$ is exactly the Jacobi identity rewritten. The Jacobi identity also follows from the associative algebra identity for commutators via the Leibniz rule.

## Worked example

For $n=3$, the Lie algebra $\mathfrak{so}(3)$ has dimension $3\cdot2/2=3$ and consists of skew-symmetric $3\times3$ matrices. With basis
$$E_1=\begin{pmatrix}0&0&0\\0&0&-1\\0&1&0\end{pmatrix},\quad E_2=\begin{pmatrix}0&0&1\\0&0&0\\-1&0&0\end{pmatrix},\quad E_3=\begin{pmatrix}0&-1&0\\1&0&0\\0&0&0\end{pmatrix},$$
one computes $[E_1,E_2]=E_3$ and cyclic permutations. In a Lie algebra where $[X,[Y,Z]]=3W$ and $[Y,[Z,X]]=5W$, the Jacobi identity forces $[Z,[X,Y]]=-8W$, so the scalar coefficient is $-8$. For the Heisenberg algebra with $k=2$, the dimension is $2\cdot2+1=5$.

## Counterexample

Define a bilinear alternating bracket on $\mathbb R^3$ with basis $e_1,e_2,e_3$ by $[e_1,e_2]=e_1$, $[e_2,e_3]=e_2$ and $[e_3,e_1]=e_3$. The Jacobi identity on $e_1,e_2,e_3$ gives
$$[e_1,[e_2,e_3]]+[e_2,[e_3,e_1]]+[e_3,[e_1,e_2]]=[e_1,e_2]+[e_2,e_3]+[e_3,e_1]=e_1+e_2+e_3\ne0.$$
Thus this alternating bracket is not a Lie bracket; alternation alone is insufficient.

## Common misconceptions

A Lie bracket is neither associative nor commutative; it is alternating and satisfies the Jacobi identity. Also, the matrix commutator is not zero merely because the matrices are nonzero, and a Lie algebra over a field of characteristic two requires separate treatment of alternation and skew-symmetry.

## Related concepts

Builds on matrix Lie groups and group definitions. It leads to the adjoint representation, the Killing form, root systems and Lie's theorems.
