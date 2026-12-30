# Curvature forms on bundles

The curvature form of a connection measures the failure of horizontal lifts to commute. It is a Lie-algebra-valued horizontal two-form satisfying Cartan's structure equation and the Bianchi identity.

## Definition

Let $\omega\in\Omega^1(P;\mathfrak g)$ be a connection one-form on a principal $G$-bundle. The curvature two-form is
$$\Omega=d\omega+\frac12[\omega,\omega],$$
where the bracket is extended to Lie-algebra-valued forms; for matrix groups one uses the convention $\Omega=d\omega+\omega\wedge\omega$. Locally on the base with gauge potential $A_\alpha$,
$$F_\alpha=dA_\alpha+\frac12[A_\alpha,A_\alpha]=dA_\alpha+A_\alpha\wedge A_\alpha$$
for matrix-valued potentials. For an abelian structure group the bracket vanishes and $F=dA$. The curvature form is horizontal, meaning it vanishes on vertical vector fields, and is equivariant: $R_g^*\Omega=\operatorname{Ad}_{g^{-1}}\Omega$.

## Theorem and proof

**Theorem.** The curvature two-form satisfies Cartan's structure equation $\Omega=d\omega+\frac12[\omega,\omega]$ and the Bianchi identity
$$d\Omega+[\omega,\Omega]=0,$$
or in local matrix gauge language $dF+A\wedge F-F\wedge A=0$. On an $n$-dimensional base with Lie algebra dimension $d$, a Lie-algebra-valued curvature two-form has $\binom n2 d$ independent scalar components. A connection is flat, meaning $\Omega=0$, if and only if its restricted holonomy is trivial; on a simply connected base flatness is equivalent to path-independent parallel transport.

**Proof sketch.** Horizontal equivariance of $\omega$ implies equivariance and horizontality of $d\omega$ and $\frac12[\omega,\omega]$, so $\Omega$ descends locally to a two-form $F_\alpha$ on the base. In matrix notation $F_\alpha=dA_\alpha+A_\alpha\wedge A_\alpha$ follows from the fundamental vector field normalization $\omega(A^*)=A$ and the Maurer-Cartan equation for the right-invariant Maurer-Cartan form on $G$. Differentiating $F$ and using $d^2=0$ plus the graded Leibniz rule gives the Bianchi identity; the bracket terms cancel because the Lie bracket satisfies the Jacobi identity. A two-form on an $n$-dimensional space is determined by $\binom n2$ coordinate two-form components, and each component lies in $\mathfrak g$ of dimension $d$, giving the count. Flatness means the horizontal distribution is integrable; on a simply connected base this gives a global parallel frame and trivial restricted holonomy.

## Worked example

On $\mathbb R^2$ take the abelian $U(1)$ connection $A=3x\,dy+5y\,dx$. Then
$$F=dA=3\,dx\wedge dy-5\,dx\wedge dy=-2\,dx\wedge dy.$$
For the connection $A=3x\,dy$ the curvature is $3\,dx\wedge dy$, and its flux over the rectangle $[0,2]\times[0,4]$ is $3\cdot2\cdot4=24$. On a three-dimensional base with a two-dimensional Lie algebra, a $\mathfrak g$-valued two-form has $\binom32\cdot2=6$ scalar components.

## Counterexample

For a nonabelian connection one cannot omit the quadratic term $A\wedge A$: if $A=g^{-1}dg$ is a pure gauge on an open set, then $dA=-A\wedge A$, so $dA$ alone is nonzero even though the connection is flat and the full curvature $dA+A\wedge A$ vanishes. Conversely the abelian connection $A=x\,dy$ has $F=dx\wedge dy\ne0$, so a simple one-form with a nonzero exterior derivative can have nonzero curvature despite looking like a translation.

## Common misconceptions

The curvature form is a horizontal Lie-algebra-valued two-form on the principal bundle, not an ordinary scalar two-form on the base; locally it is represented by $F_\alpha$ with an inhomogeneous transformation law. In nonabelian gauge theory the bracket or wedge term is essential. Also, zero curvature gives path independence only on simply connected domains; flat connections on nontrivial bundles can have nontrivial holonomy through the fundamental group.

## Related concepts

Builds on connections on principal bundles and exterior forms. It leads to holonomy, Chern classes, Pontryagin classes and gauge-theoretic instantons.
