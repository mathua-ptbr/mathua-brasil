# Zariski topology on affine space

The Zariski topology declares polynomial vanishing sets to be closed. It is much coarser than the Euclidean topology over typical fields because every nonempty open set is huge and two distinct points cannot be separated by disjoint opens on a positive-dimensional space. The finite-field case is a sharp exception: the available points are finite, so the induced topology becomes discrete and counting closed sets is a genuine combinatorial exercise.

## Definitions and hypotheses

On $\mathbb{A}^n_k$ the Zariski topology has closed sets $V(I)$ for ideals $I\subset k[x_1,\dots,x_n]$. A principal open set is
$$D(f) = \{P\in k^n : f(P)\neq 0\} = \mathbb{A}^n_k\setminus V(f).$$
The sets $D(f)$ form a basis of the Zariski topology because $D(f)\cap D(g)=D(fg)$ and $\mathbb{A}^n_k\setminus V(I)=\bigcup_{f\in I}D(f)$.

**Definition.** For a subset $A\subset \mathbb{A}^n_k$ the closure $\overline{A}$ is the smallest Zariski closed set containing $A$, hence
$$\overline{A}=V(I(A)),\qquad I(A)=\{f\in k[x_1,\dots,x_n]: f(P)=0 \text{ for all } P\in A\}.$$
A nonempty closed set is irreducible when it is not the union of two proper closed subsets. A point is closed when it equals $V(\mathfrak{m}_P)$ with $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$.

## Theorem and proof

**Theorem.** Let $k$ be an algebraically closed field. The proper closed subsets of the affine line $\mathbb{A}^1_k$ are exactly the finite subsets. Hence a nonempty open subset of $\mathbb{A}^1_k$ is cofinite and the Zariski topology is not Hausdorff.

**Proof sketch.** If $f\in k[x]$ is a nonzero polynomial, it has only finitely many roots because $k$ is a field and therefore a domain. Thus $V(f)$ is finite. Conversely if $F=\{a_1,\dots,a_r\}\subset k$ is finite, then $F=V\bigl(\prod_{i=1}^r(x-a_i)\bigr)$ is closed. Two distinct nonempty open sets are cofinite and therefore intersect in a nonempty set, which rules out a Hausdorff separation. This derivation relies on the algebraic closed property only to keep all roots in $k$ and it establishes the cofinite classification.

When $k=\mathbb{F}_q$ is finite, the polynomial $x^q-x$ vanishes at every element of $\mathbb{F}_q$, yet it is not the zero polynomial for $q>1$. Evaluation on points therefore loses information about the ideal, and every subset of the $q$ points is closed because it is finite.

## Worked example and failure modes

**Worked example.** Over $\mathbb{F}_5$ the affine line has five points. Every subset of those five points is finite and hence occurs as the zero set of a product of linear factors, so every subset is closed. The number of closed subsets is $2^5=32$. For the polynomial $f(x)=x^2-1$ the roots in $\mathbb{F}_5$ are 1 and $4=-1$, so $V(f)=\{1,4\}$ and the principal open $D(f)$ contains the remaining 3 points 0,2,3.

**Counterexample.** The claim that every irreducible topological space is Hausdorff fails dramatically for the Zariski topology on $\mathbb{A}^1_{\mathbb{C}}$. The space is irreducible because the intersection of two nonempty open sets is nonempty, yet distinct points cannot be separated by disjoint open neighborhoods.

**Common mistake.** Over a finite field one sometimes assumes $x^q-x=0$ as a polynomial because it vanishes at every field element. That confuses a function with a polynomial: $V(x^q-x)$ is all of $\mathbb{F}_q$, but the ideal $(x^q-x)$ is not the unit ideal. Closed sets are determined by pointwise vanishing, while ideal equality retains polynomial identity.

## Related concepts

This lesson builds on affine algebraic sets. It supports coordinate rings, Hilbert Nullstellensatz and projective varieties, where closed points and Zariski density play the same roles.
