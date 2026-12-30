# Minimal submanifolds and mean curvature

Minimal submanifolds are critical points of area. For a surface in Euclidean space their mean curvature vanishes, so principal curvatures occur in opposite pairs and Gaussian curvature is nonpositive.

## Definition

A smooth submanifold $\Sigma^k\subseteq M^n$ is minimal if its mean curvature vector
$$H=\frac1k\operatorname{tr}_g\mathrm{II}=\frac1k\sum_{a=1}^k\mathrm{II}(e_a,e_a)$$
vanishes at every point, where $e_1,\dots,e_k$ is an orthonormal tangent frame. For a hypersurface this is equivalent to $\operatorname{tr}S=\sum k_i=0$. Equivalently, for every compactly supported smooth normal variation $V$, the first variation of area satisfies $\delta A(V)=0$. Minimality is a local condition on the second fundamental form; global minimality of area is a different property.

## Theorem and proof

**Theorem.** A submanifold is minimal if and only if the first variation of area vanishes for all compactly supported normal variations. For a minimal surface in Euclidean space with principal curvatures $k_1,k_2$ one has $k_2=-k_1$, hence $K=k_1k_2=-k_1^2\le0$. The catenoid and the helicoid are minimal surfaces in $\mathbb R^3$. A minimal hypersurface in $\mathbb R^n$ has the sum of its $n-1$ principal curvatures equal to zero.

**Proof sketch.** Let $F(t,s)$ be a normal variation with variation field $V$ compactly supported. Differentiating the area integrand with respect to $t$ at $t=0$ gives
$$\frac d{dt}\Big|_{t=0}A(F_t)=-\int_\Sigma\langle H,V\rangle\,dA.$$
The integrand comes from the variation of the volume element and the mean curvature term; the divergence term integrates to zero because $V$ has compact support. Thus the first variation vanishes for all $V$ exactly when $H=0$. For a surface, $H=(k_1+k_2)/2=0$ forces $k_2=-k_1$, so $K=\det S=-k_1^2$. For a hypersurface of dimension $k$, the trace condition is the sum of the $k=n-1$ principal curvatures.

## Worked example

The catenoid with waist parameter $a$ has parametrization
$$X(u,v)=(a\cosh(v/a)\cos u,\ a\cosh(v/a)\sin u,\ v).$$
Its principal curvatures are $\pm1/(a\cosh^2(v/a))$. At the waist $v=0$ with $a=2$ they are $1/2$ and $-1/2$, so the mean curvature is 0, the Gaussian curvature is $K=(1/2)(-1/2)=-1/4$, and the squared norm of the second fundamental form is $(1/2)^2+(-1/2)^2=1/2$.

## Counterexample

The round sphere of radius $R$ has principal curvatures $1/R$ and $1/R$, so its mean curvature is $1/R\ne0$ and it is not minimal. The cylinder of radius $R$ has principal curvatures $1/R$ and 0, so its mean curvature is $1/(2R)\ne0$; its Gaussian curvature is zero but it is not a minimal surface. Thus zero Gaussian curvature and minimality are different conditions.

## Common misconceptions

Minimal does not mean flat: the catenoid has nonzero negative Gaussian curvature and is minimal. Conversely a cylinder is flat but not minimal. For a minimal hypersurface of dimension at least three, principal curvatures need not occur in opposite pairs; only their sum vanishes.

## Related concepts

Builds on the second fundamental form and the minimal surface equation. It leads to stability of minimal surfaces, the Plateau problem and calibrated geometry.
