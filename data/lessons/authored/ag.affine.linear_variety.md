# Linear varieties and affine subspaces

Linear varieties are the affine algebraic sets cut out by linear polynomials. They are the simplest varieties and the ones whose solutions are governed entirely by linear algebra: the solution set of a linear system is either empty or an affine subspace whose dimension is the number of variables minus the rank of the coefficient matrix. Over finite fields this description turns dimension into an exact point count.

## Definitions and hypotheses

Let $k$ be a field and let $A\in M_{m\times n}(k)$ and $b\in k^m$. The solution set of the linear system $Ax=b$ is
$$X=\{x\in k^n:Ax=b\}.$$
Each row of $A$ is a linear polynomial $\sum_{j=1}^n a_{ij}x_j-b_i=0$, so $X$ is an affine algebraic set. A nonempty set of this form is an affine subspace of $\mathbb{A}^n_k$ of dimension $n-\operatorname{rank}(A)$.

**Definition.** An affine linear variety in $\mathbb{A}^n_k$ is a set of the form $V(L)$ where $L$ is a collection of affine linear polynomials. Its direction space is the kernel $\ker(A)$ of the homogeneous linear part. The codimension is the dimension of the row space of $A$, which equals $\operatorname{rank}(A)$ when the system is consistent.

## Theorem and proof

**Theorem.** Let $A\in M_{m\times n}(k)$ with $r=\operatorname{rank}(A)$. If $b\notin\operatorname{im}(A)$ then the system $Ax=b$ has no solutions and $X=\emptyset$. If $b\in\operatorname{im}(A)$ then $X=x_0+\ker(A)$ for any particular solution $x_0$, so $X$ is an affine subspace of dimension $n-r$. Over the finite field $\mathbb{F}_q$ such a nonempty subspace has exactly $q^{n-r}$ points.

**Proof sketch.** Row reduction of the augmented matrix $[A\mid b]$ produces $r$ pivot rows and $m-r$ zero rows; a zero row with nonzero right side is inconsistent, while otherwise a particular solution exists by back substitution. The homogeneous system $Ay=0$ has $n-r$ free variables, so $\ker(A)$ has dimension $n-r$ by the rank-nullity theorem. Every solution of $Ax=b$ differs from $x_0$ by an element of $\ker(A)$, which gives $X=x_0+\ker(A)$. Over $\mathbb{F}_q$ an $(n-r)$-dimensional vector space has $q^{n-r}$ elements. This derivation shows that the geometric dimension is exactly the linear-algebraic nullity.

Consequently two affine subspaces obtained by different equation lists coincide precisely when their solution sets and ideals agree, so redundant equations do not change the variety but do change the presentation.

## Worked example and failure modes

**Worked example.** In $\mathbb{A}^3_{\mathbb{F}_3}$ impose the equations $x+y+z=1$ and $x-y=0$. The coefficient matrix has rows $(1,1,1)$ and $(1,-1,0)$ over $\mathbb{F}_3$. The determinant of the first two columns is $-1-1=-2\equiv1\not\equiv0$, so the rank is 2. The solution set therefore has dimension $3-2=1$ and contains $3^1=3$ points. Solving gives $y=x$ and $z=1-2x=1+x$ in $\mathbb{F}_3$, so the points are $(0,0,1),(1,1,2),(2,2,0)$.

**Counterexample.** The equations $x=0$ and $x=1$ in $\mathbb{A}^1_k$ are inconsistent, so their common zero set is empty. The empty set is an affine algebraic set but is not an affine subspace, and its dimension is conventionally minus infinity. One must check consistency before applying the formula $n-\operatorname{rank}(A)$.

**Common mistake.** A frequent error is to subtract the number of equations from the ambient dimension even when the equations are dependent. For example the system $x=0$ and $2x=0$ in $\mathbb{A}^2$ has two equations but rank one, so its solution dimension is $2-1=1$ (the $y$-axis) and not $2-2=0$. Always compute the rank of the coefficient matrix rather than counting rows.

## Related concepts

This lesson builds on affine algebraic sets and linear systems. It underlies projective subspaces, tangent spaces as linear varieties and tangent approximations to smooth points.
