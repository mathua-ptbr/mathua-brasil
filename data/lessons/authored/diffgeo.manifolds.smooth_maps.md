# Smooth maps and diffeomorphisms

Smooth maps are the morphisms of smooth manifolds, and diffeomorphisms are their isomorphisms. The differential carries the local first-order information and the chain rule controls compositions.

## Definition

Let $M^m$ and $N^n$ be smooth manifolds. A map $f:M\to N$ is smooth if for every $p\in M$ there are charts $(U,\varphi)$ around $p$ and $(V,\psi)$ around $f(p)$ with $f(U)\subseteq V$ such that $\psi\circ f\circ\varphi^{-1}:\varphi(U)\cap f^{-1}(V)\to\psi(V)$ is smooth. A diffeomorphism is a smooth bijection with smooth inverse. An everywhere invertible differential makes $f$ a local diffeomorphism; a global diffeomorphism also requires bijectivity.

## Theorem and proof

**Theorem.** For smooth maps $f:M\to N$ and $g:N\to P$,
$$d(g\circ f)_p=dg_{f(p)}\circ df_p.$$
If $f$ is a diffeomorphism then $df_p$ is an isomorphism for every $p$; if $df_p$ is invertible at $p$, then $f$ restricts to a local diffeomorphism near $p$.

**Proof sketch.** In charts the derivative of a composition is the product of Jacobian matrices, which gives the chain rule. If $f^{-1}$ is smooth then $d(f^{-1})_{f(p)}\circ df_p=I$. If $df_p$ is invertible, the coordinate map has invertible Jacobian, so $m=n$ and the inverse function theorem yields a smooth local inverse.

## Worked example

Define $F:\mathbb R^2\to\mathbb R^2$ by $F(x,y)=(e^x\cos y,e^x\sin y)$. Its Jacobian is
$$DF(x,y)=\begin{pmatrix}e^x\cos y&-e^x\sin y\\e^x\sin y&e^x\cos y\end{pmatrix}.$$
The determinant is $e^{2x}(\cos^2y+\sin^2y)=e^{2x}>0$. At $(0,0)$ the determinant is 1, so $F$ is a local diffeomorphism near every point. It is not a global diffeomorphism because $F(x,y+2\pi)=F(x,y)$.

## Counterexample

The map $f(x)=x^3$ on $\mathbb R$ is smooth and bijective, but $f'(0)=0$ and the inverse $f^{-1}(y)=y^{1/3}$ is not differentiable at 0. Thus a smooth bijection need not be a diffeomorphism.

## Common misconceptions

Bijectivity alone does not give a diffeomorphism; the inverse must be smooth. Also, invertibility of one differential gives only a local diffeomorphism. The exponential map example is locally invertible everywhere yet periodic and not globally injective.

## Related concepts

Builds on smooth atlases and transition maps. It prepares tangent maps and differentials and is used in immersions and submersions.
