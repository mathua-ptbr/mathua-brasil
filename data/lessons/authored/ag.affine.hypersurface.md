# Affine hypersurfaces

An affine hypersurface is the zero locus of a single nonconstant polynomial in affine space. Despite the simplicity of one equation, hypersurfaces exhibit the main phenomena of algebraic geometry: reducibility when the polynomial factors, singularities where all partial derivatives vanish and dimension dropping by exactly one over a field. Counting monomials and points in hypersurfaces provides direct computational checks of these structural properties.

## Definitions and hypotheses

Let $k$ be a field and let $0\neq f\in k[x_1,\dots,x_n]$ be a nonconstant polynomial. The affine hypersurface defined by $f$ is
$$H_f=V(f)=\{P\in k^n:f(P)=0\}.$$
The polynomial is usually required to be squarefree so that $I(H_f)=(f)$ is radical, though the zero set itself does not depend on removing repeated factors.

**Definition.** The degree of $H_f$ is the total degree of a squarefree defining polynomial $f$. For $k$ algebraically closed, the principal ideal $(f)$ is prime if and only if $f$ is irreducible in the unique factorization domain $k[x_1,\dots,x_n]$. A point $P\in H_f$ is smooth when the gradient $\nabla f(P)=(\partial f/\partial x_1(P),\dots,\partial f/\partial x_n(P))$ is nonzero; otherwise $P$ is singular.

## Theorem and proof

**Theorem.** Let $k$ be algebraically closed and let $f\in k[x_1,\dots,x_n]$ be a nonzero nonunit polynomial. Then every irreducible component of $V(f)$ has dimension $n-1$. If $f$ is irreducible then $V(f)$ is irreducible of dimension $n-1$, and $I(V(f))=(f)$.

**Proof sketch.** The coordinate ring $k[x_1,\dots,x_n]/(f)$ has Krull dimension $n-1$ by the principal ideal theorem because $f$ is a nonunit in a polynomial ring of dimension $n$. Its minimal prime ideals correspond to irreducible components of $V(f)$, and each minimal prime over a principal nonzero ideal has height one, so every component has codimension one. When $f$ is irreducible the principal ideal is prime and the quotient is a domain, hence the zero set is irreducible. This derivation uses the dimension of polynomial rings and the height theorem for principal ideals.

For $n=2$ the result specializes to plane affine curves: every irreducible plane curve has dimension one, while the plane itself has dimension two.

## Worked example and failure modes

**Worked example.** Consider $H=V(y^2-x^3)\subset\mathbb{A}^2_k$ over an algebraically closed field of characteristic not equal to 2 or 3. The polynomial $f=y^2-x^3$ is irreducible in $k[x,y]$ because as a polynomial in $y$ over $k(x)$ it has degree two and $x^3$ is not a square in $k(x)$, since its valuation at $x$ is odd. Equivalently the map $k[x,y]/(y^2-x^3)\to k[t]$ sending $x\mapsto t^2$ and $y\mapsto t^3$ is injective and its fraction field is $k(t)$, so the quotient is a domain. Thus $H$ is an irreducible curve. The partial derivatives are $f_x=-3x^2$ and $f_y=2y$, which vanish simultaneously only at $(0,0)$, so the cusp is singular at the origin and smooth elsewhere.

**Counterexample.** A hypersurface need not be smooth: the cusp $y^2=x^3$ above has a singular point at $(0,0)$ where the gradient vanishes. Also a hypersurface need not be irreducible: $V(x^2-y^2)=V(x-y)\cup V(x+y)$ is the union of two lines over a field of characteristic not equal to 2, so its defining polynomial factors and the zero set has two components.

**Common mistake.** Writing $V(x^2)=V(x)$ is correct as sets but wrong as a radical ideal calculation: the squarefree polynomial is $x$, and the coordinate ring of the reduced hypersurface is $k[x]/(x)$, not $k[x]/(x^2)$. Confusing the zero set with a nonreduced scheme structure causes dimension and intersection calculations to retain nilpotents that are invisible on points.

## Related concepts

This lesson builds on affine algebraic sets and polynomial factorization. It prepares projective hypersurfaces, Bezout's theorem for curves and singular loci defined by Jacobian ideals.
