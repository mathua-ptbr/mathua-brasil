# Tangent maps and differentials

The differential of a smooth map is the linear map on tangent vectors induced by differentiating curves through a point. In coordinates it is represented by the Jacobian matrix.

## Definition

For a smooth map $f:M^m\to N^n$ and $p\in M$, the differential $df_p:T_pM\to T_{f(p)}N$ sends the velocity class $[\gamma]$ of a smooth curve with $\gamma(0)=p$ to $[f\circ\gamma]$. In local coordinates $x$ and $y$, the matrix entries are $(df_p)^i{}_j=\partial\hat f^i/\partial x^j$ at $x(p)$. This is an $n\times m$ matrix. The differential is linear and vanishes on the zero tangent vector.

## Theorem and proof

**Theorem.** If $f$ and $g$ are smooth then $d(g\circ f)_p=dg_{f(p)}\circ df_p$. A diffeomorphism has invertible differential at every point, with inverse $d(f^{-1})_{f(p)}$. The map $f$ is an immersion at $p$ exactly when $df_p$ is injective and a submersion at $p$ exactly when $df_p$ is surjective.

**Proof sketch.** For a curve $\gamma$ with $\gamma(0)=p$ and $\gamma'(0)=v$, differentiate $g\circ f\circ\gamma$ at 0 by the chain rule to obtain $dg_{f(p)}(df_p(v))$. Coordinate differentiation gives the Jacobian formula. Applying the chain rule to $f^{-1}\circ f=\mathrm{id}$ proves the inverse statement.

## Worked example

Let $f:\mathbb R^2\to\mathbb R^3$ be $f(x,y)=(x,y,x^2+y^2)$. The Jacobian at $(x,y)$ is
$$df_{(x,y)}=\begin{pmatrix}1&0\\0&1\\2x&2y\end{pmatrix}.$$
At $(1,2)$ applying $df$ to $v=(3,-1)$ gives
$$df_{(1,2)}(3,-1)=(3,-1,2\cdot3+4\cdot(-1))=(3,-1,2).$$
The first two rows show rank 2 everywhere, so $f$ is an immersion.

## Counterexample

For $f(x)=x^2$ at $p=0$ the differential is multiplication by $f'(0)=0$, hence not injective. The map is smooth but is not an immersion at 0.

## Common misconceptions

Do not confuse the differential of a map $f:M\to N$ with the exterior derivative $df:T_pM\to\mathbb R$ of a scalar function, which is a covector. In coordinates these objects have different shapes and transposing them without a metric is invalid.

## Related concepts

Builds on smooth maps and diffeomorphisms plus parametric derivatives. It leads to immersions and submersions, the cotangent bundle and Lie derivatives.
