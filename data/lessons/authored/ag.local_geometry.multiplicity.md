# Intersection multiplicity

Intersection multiplicity measures how strongly two curves or subvarieties meet at a point. It is defined algebraically as the length of the local quotient ring by the two defining equations, which automatically counts tangency with higher weight than transverse crossing. Multiplicities are additive and finite at isolated intersections, and Bezout's theorem computes their global sum from degrees.

## Definitions and hypotheses

Let $X$ be a smooth surface over an algebraically closed field $k$ and let $C,D\subset X$ be two curves meeting at a point $P$ with local defining equations $f,g$ in the regular local ring $R=\mathcal{O}_{X,P}$. The intersection multiplicity of $C$ and $D$ at $P$ is
$$I_P(C,D)=\dim_k R/(f,g).$$
For plane curves $X=\mathbb{A}^2_k$ this is $\dim_k k[[x,y]]/(f,g)$ because completion preserves quotient length.

**Definition.** For a plane curve $C=V(f)$ at a point $P$ the multiplicity of $C$ at $P$ is the smallest total degree of a nonzero term in the Taylor expansion of $f$ about $P$. A branch is smooth at $P$ when this multiplicity is one. The intersection multiplicity is positive precisely when $P\in C\cap D$ and is infinite if $C$ and $D$ share a common local component.

## Theorem and proof

**Theorem.** Let $C,D$ be plane curves over an algebraically closed field with no common component. Then for every $P\in C\cap D$ the quotient $k[[x,y]]/(f,g)$ has finite dimension, the intersection multiplicity $I_P(C,D)$ is a positive integer, and:
1. $I_P(C,D)=1$ when $C$ and $D$ meet transversely with distinct tangent lines.
2. $I_P(C,D)\ge m_P(C)\,m_P(D)$, with equality for generic tangent cones.
3. Intersection multiplicity is additive: $I_P(C,D_1\cup D_2)=I_P(C,D_1)+I_P(C,D_2)$.
4. Summing over all projective intersection points recovers $\deg C\deg D$ by Bezout's theorem.

**Proof sketch.** Localizing at $P$ and completing gives a power series ring $R=k[[x,y]]$, which is regular of dimension two. If $f$ and $g$ have no common factor then $(f,g)$ is $\mathfrak{m}$-primary, so $R/(f,g)$ has finite length equal to its dimension over $k$. When the tangent lines are distinct, a linear coordinate change places them at $f=x+$ higher terms and $g=y+$ higher terms, and then $R/(f,g)\cong k$ of dimension one. For the additivity let $D_1=V(g_1),D_2=V(g_2)$; the quotient $R/(f,g_1g_2)$ sits in an exact sequence with kernels $R/(f,g_1)$ and $R/(f,g_2)$, and dimensions add in exact sequences of finite-length modules. The global statement is Bezout's theorem. This derivation shows why algebraically counting lengths automatically encodes tangency.

## Worked example and failure modes

**Worked example.** In $\mathbb{A}^2_k$ let $C=V(y-x^2)$ be the parabola and $D=V(y)$ the $x$-axis. Their intersection points satisfy $y=0$ and $0=x^2$, so the only point is $P=(0,0)$. Locally
$$k[[x,y]]/(y-x^2,y)\cong k[[x]]/(x^2),$$
which has basis $1,x$ and dimension 2. Thus $I_P(C,D)=2$: the $x$-axis is tangent to the parabola at the origin and meets it with multiplicity two. By contrast the vertical line $V(x)$ meets $C$ at $P$ with
$$k[[x,y]]/(y-x^2,x)\cong k[[y]]/(y)\cong k,$$
so $I_P(C,V(x))=1$ because the line is transverse to the parabola at the origin.

**Counterexample.** If two curves share a common component, intersection multiplicity is not finite. For $C=V(y)$ and $D=V(y(y-1))$ in the affine plane, the local equation $g=y(y-1)$ shares the factor $y$ with $f=y$, so at every point of the $x$-axis the quotient $R/(y,y(y-1))$ is not zero-dimensional and $I_P$ is undefined as a finite length. Bezout's hypothesis excluding common components is therefore necessary.

**Common mistake.** A student may count only distinct intersection points and ignore multiplicity. The tangent parabola and the $x$-axis above have one distinct intersection point but intersection multiplicity two. In projective Bezout counting a cubic and a line gives three counted with multiplicity, not necessarily three distinct points; one must include the local lengths or multiplicities at each point.

## Related concepts

This lesson builds on local rings, smooth points and factoring polynomial equations. It underpins Bezout's theorem, intersection theory on surfaces and the definition of delta invariants of plane curve singularities.
