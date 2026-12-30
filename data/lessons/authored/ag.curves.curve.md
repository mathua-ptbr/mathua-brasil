# Algebraic curves

An algebraic curve is a one-dimensional algebraic variety. Its study is the bridge between algebraic geometry and Riemann surface theory, with complete smooth curves governed by their genus and function field. Plane curves provide concrete examples where the degree determines the arithmetic genus, while normalization connects singular plane models to smooth projective curves of the same function field.

## Definitions and hypotheses

Let $k$ be an algebraically closed field. A projective algebraic curve over $k$ is a one-dimensional closed subvariety $C\subset\mathbb{P}^n_k$. It is irreducible when its homogeneous coordinate ring is a domain, and complete because projective space is complete. A plane projective curve is $C=V_h(F)$ for a squarefree homogeneous polynomial $F\in k[x_0,x_1,x_2]$ of degree $d\ge1$.

**Definition.** The genus of a smooth projective curve $C$ is $g=\dim_k H^0(C,\Omega^1_C)$, the dimension of the space of holomorphic differentials. For a smooth plane curve $C=V_h(F)$ of degree $d$ the genus is
$$g=\frac{(d-1)(d-2)}{2}.$$
An affine curve is the intersection of a projective curve with an affine chart; it has the same function field but lacks points at infinity.

## Theorem and proof

**Theorem.** Let $C$ be a smooth irreducible projective plane curve of degree $d\ge1$ over an algebraically closed field. Then $C$ has genus $g=(d-1)(d-2)/2$, its canonical divisor has degree $2g-2=d(d-3)$ and for any line $L\subset\mathbb{P}^2_k$ not contained in $C$ the intersection $C\cap L$ consists of $d$ points counted with multiplicity. Two smooth projective plane curves of degrees $m$ and $n$ meeting with no common component intersect in $mn$ points counted with multiplicity.

**Proof sketch.** The adjunction formula for a smooth hypersurface $C$ of degree $d$ in $\mathbb{P}^2$ gives $K_C=(K_{\mathbb{P}^2}+C)|_C=(-3+d)H|_C$, where $H$ is the hyperplane class of degree one on a line. Thus $\deg K_C=d(d-3)=2g-2$, which solves to $g=(d-1)(d-2)/2$. Since the canonical divisor degree equals $2g-2$ and $C$ is smooth, the definition gives the genus formula. Intersections with a line follow because restricting the defining polynomial of $C$ to the line gives a binary form of degree $d$, whose roots over an algebraically closed field are counted with multiplicity. Bezout's theorem follows from the resultant degree calculation. This derivation ties degree, canonical class and genus into a single divisor computation.

Smoothness is essential: adjunction requires $C$ to be a smooth Cartier divisor, and singular plane curves can have genus strictly smaller than the arithmetic genus formula.

## Worked example and failure modes

**Worked example.** A smooth plane cubic $C=V_h(F)$ of degree 3 over $\mathbb{C}$ has genus
$$g=\frac{(3-1)(3-2)}{2}=\frac{2\cdot1}{2}=1.$$
Its canonical divisor degree is $2g-2=0$, and the degree of the restriction of the cubic is 3 times the line intersection count. The Fermat cubic $F=x_0^3+x_1^3+x_2^3$ is smooth because its partial derivatives $3x_i^2$ vanish simultaneously only at the origin, which is not a projective point, provided the characteristic is not 3. It has genus one and is an elliptic curve once a rational point is chosen as origin.

**Counterexample.** The singular plane cubic $C=V_h(y^2z-x^3)$ has the arithmetic genus formula value $(3-1)(3-2)/2=1$, yet its normalization is $\mathbb{P}^1$ of genus 0. The formula applies only to smooth plane curves, or to the arithmetic genus of the singular model. Here the cusp at $[0:0:1]$ drops the geometric genus by one, so using the plane degree formula without checking smoothness reports the wrong genus.

**Common mistake.** Students often treat the affine part of a plane curve as the whole curve and forget points at infinity. The affine curve $y^2=x^3-x$ misses its point at infinity. Homogenizing with coordinates $[z:x:y]$ gives $y^2z=x^3-xz^2$; setting $z=0$ forces $x=0$, so $[0:0:1]$ is the unique point at infinity. Projective closure is required before applying Bezout and genus formulas.

## Related concepts

This lesson builds on projective varieties, dimension and singularities. It leads to valuations, divisors, genus, Riemann-Roch and elliptic curves, all central to the theory of curves.
