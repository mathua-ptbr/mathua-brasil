# Dimension of varieties

Dimension is a local and global invariant measuring the number of independent parameters on a variety. Algebraically it is the Krull dimension of the coordinate ring, equivalently the transcendence degree of the function field, literally the maximum length of a chain of prime ideals. For a variety cut out by independent equations the expected dimension is ambient dimension minus codimension, but nonindependent equations can leave larger components.

## Definitions and hypotheses

Let $X$ be a nonempty affine algebraic set over a field $k$. The Krull dimension of a ring $R$ is the supremum of lengths $d$ of chains of prime ideals $\mathfrak{p}_0\subsetneq\mathfrak{p}_1\subsetneq\dots\subsetneq\mathfrak{p}_d$. The dimension of $X$ is
$$\dim X=\dim k[X],$$
and for an irreducible variety over $k$ this equals $\operatorname{trdeg}_k k(X)$.

**Definition.** The codimension of an irreducible closed subset $Y\subset X$ is $\operatorname{codim}(Y,X)=\dim X-\dim Y$. For a closed point $P\in X$ the local dimension $\dim\mathcal{O}_{X,P}$ is the Krull dimension of the local ring at $P$, and for a variety of finite type over a field this local dimension equals $\dim X$ at every closed point.

## Theorem and proof

**Theorem.** Let $X\subset\mathbb{A}^n_k$ be an affine algebraic set with irreducible components $X_1,\dots,X_r$. Then $\dim X=\max_i\dim X_i$. If $X$ is cut out by $r$ equations $f_1,\dots,f_r$ that form a regular sequence, then every irreducible component of $X$ has dimension $n-r$. In particular every hypersurface $V(f)$ has all components of dimension $n-1$, while the union of two planes and a line in $\mathbb{A}^3$ has dimension two rather than a smaller expected value.

**Proof sketch.** Minimal prime ideals of $k[X]$ correspond to irreducible components, and a chain of primes can be refined to a maximal chain ending at a minimal prime; the maximum length is achieved at some minimal prime, which gives the max formula. For the complete intersection statement, the principal ideal theorem shows each successive quotient by nonzero nonzerodivisor $f_i$ lowers Krull dimension by exactly one when $f_i$ avoids the minimal primes of the previous quotient. Hence $\dim k[x_1,\dots,x_n]/(f_1,\dots,f_r)=n-r$. This derivation shows that the naive equation-count formula requires the regular-sequence hypothesis.

Noether normalization provides an alternative proof of the dimension formula for affine varieties over a field: there is a finite surjective morphism $X\to\mathbb{A}^d_k$ where $d=\dim X$, and finite morphisms preserve dimension.

## Worked example and failure modes

**Worked example.** Consider $X=V(xy,xz)\subset\mathbb{A}^3_k$. The equation $x(y,z)=(0,0)$ gives two irreducible components: the plane $V(x)$ of dimension two and the line $V(y,z)$ of dimension one. Hence $\dim X=\max(2,1)=2$. The two defining equations are not a regular sequence because $x$ divides both, and subtracting two from three would give the incorrect value one.

**Counterexample.** Two equations in $\mathbb{A}^3$ need not cut out a one-dimensional variety. For $X=V(xy,xz)$ above, the dimension is two, larger than $3-2=1$, precisely because the equations share the factor $x$. Thus the codimension can be strictly smaller than the number of generators. Similarly the empty set has dimension minus infinity and requires separate conventions in dimension formulas.

**Common mistake.** A student may add or average dimensions of components, or assume that every variety defined by $r$ equations has dimension $n-r$. Dimension of a union is the maximum over its components, not a sum: the union of two axes in the plane has dimension one, not zero, and the union of the plane and line above has dimension two. Always decompose into irreducible components or verify a regular sequence before applying $n-r$.

## Related concepts

This lesson builds on function fields and irreducible varieties. It underpins tangent spaces, smoothness, intersection multiplicity and the dimension theorem for projective varieties.
