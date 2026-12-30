# Canonical divisors and differentials

Regular differential forms on a smooth curve carry the canonical divisor class, whose degree is fixed by the genus. Locally a differential is written f(t)dt and its order is the order of f, so valuations of differentials behave like those of functions. The space of holomorphic differentials has dimension equal to the genus, and its dualities connect to Riemann-Roch and Serre duality.

## Definitions and hypotheses

Let $C$ be a smooth projective curve over an algebraically closed field $k$. A rational differential $\omega$ on $C$ is locally of the form
$$\omega=f(t)\,dt$$
where $t$ is a local uniformizer at a point $P$ and $f\in k(C)$. The order of $\omega$ at $P$ is $v_P(\omega)=v_P(f)$ and the divisor is
$$\operatorname{div}(\omega)=\sum_{P\in C} v_P(\omega)P.$$
A differential is holomorphic when $v_P(\omega)\ge0$ for every $P$, equivalently when it belongs to $H^0(C,\Omega^1_C)$.

**Definition.** Any two nonzero rational differentials differ by a rational function, so all divisors of rational differentials are linearly equivalent. Their common class is the canonical divisor class, denoted $K_C$, and its degree is $\deg K_C=2g-2$. The space of holomorphic differentials has dimension $g=\dim_k H^0(C,\Omega^1_C)$.

## Theorem and proof

**Theorem.** Let $C$ be a smooth projective curve of genus $g$ over an algebraically closed field. Then:
1. The degree of every canonical divisor is $2g-2$.
2. The dimension of the space of holomorphic differentials is $g$, and more generally for any divisor $D$ on $C$, $l(D)=\deg D+1-g+l(K_C-D)$.
3. The residues of a rational differential sum to zero on $C$.
4. On $\mathbb{P}^1$ with affine coordinate $t$ the differential $dt$ has divisor $-2[\infty]$, while on an elliptic curve a nonzero holomorphic differential has divisor zero.

**Proof sketch.** Choose a nonzero rational differential $\omega$. For any rational function $f$, the divisor of $f\omega$ is $\operatorname{div}(f)+\operatorname{div}(\omega)$, and principal divisors have degree zero, so all canonical divisors share degree $\deg(\operatorname{div}(\omega))$. To compute the degree, apply Riemann-Roch to the divisor of $\omega$: the space of holomorphic differentials is $L(K_C)$ and has dimension $g$, which combined with duality yields the value $2g-2$. On $\mathbb{P}^1$ the local coordinate at infinity is $s=1/t$; since $dt=-s^{-2}ds$, the differential has a pole of order two at infinity and no other zeros or poles, so its divisor is $-2[\infty]$. This derivation connects differential orders to the canonical class and Riemann-Roch. The residue theorem follows from the local exactness of the de Rham complex and the compactness of $C$.

## Worked example and failure modes

**Worked example.** On $\mathbb{P}^1_k$ with coordinate $t=x_1/x_0$, the differential $\omega=dt$ is regular on the affine chart $x_0\neq0$ with no zeros. At infinity let $s=1/t=x_0/x_1$; then $t=s^{-1}$ and $dt=-s^{-2}ds$, so $v_\infty(dt)=-2$ and
$$\operatorname{div}(dt)=-2[\infty].$$
Since $g=0$, the canonical degree is $2\cdot0-2=-2$, matching the calculation. The space $H^0(\mathbb{P}^1,\Omega^1)$ is zero because a rational differential of degree $-2$ cannot be holomorphic everywhere.

**Counterexample.** Not every rational differential is holomorphic, and on a rational curve there are no nonzero holomorphic differentials at all. The form $t\,dt$ on $\mathbb{P}^1$ has a pole of order three at infinity: with $t=s^{-1}$, $t\,dt=s^{-1}(-s^{-2}ds)=-s^{-3}ds$, so the order is $-3$. Hence $t\,dt$ is not holomorphic despite being a polynomial differential on the affine line. Polynomial differentials on $\mathbb{A}^1$ can acquire poles at infinity and fail to extend holomorphically to the projective completion.

**Common mistake.** A student may assume that the canonical divisor has positive degree because it is called a divisor, or that every differential is automatically holomorphic. On $\mathbb{P}^1$ the canonical degree is $-2$, and $dt$ has a pole of order two at infinity. Differential forms are sections of a line bundle whose sign and degree must be checked, and a global holomorphic differential must satisfy the no-pole condition at every point including points at infinity.

## Related concepts

This lesson builds on canonical divisors, genus and line bundles. It leads to Serre duality, Hodge theory on curves and the classification of curves by their canonical embeddings.
