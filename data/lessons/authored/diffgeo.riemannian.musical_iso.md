# Musical isomorphisms

A Riemannian metric identifies tangent and cotangent spaces by lowering and raising indices. These maps are inverse bundle isomorphisms and make gradients coordinate-independent.

## Definition

At each point of a Riemannian manifold $(M,g)$, the flat map
$$\flat:T_pM\to T_p^*M,\qquad v\mapsto g_p(v,\cdot),$$
sends $v$ to the covector $w\mapsto g_p(v,w)$. Its inverse is the sharp map $\sharp:T_p^*M\to T_pM$. In coordinates, if $v=v^j\partial_j$ then $(v^\flat)_i=g_{ij}v^j$, and if $\alpha=\alpha_i\,dx^i$ then $(\alpha^\sharp)^j=g^{ij}\alpha_i$. The gradient of a smooth function is $\operatorname{grad}f=(df)^\sharp$.

## Theorem and proof

**Theorem.** Because $g_p$ is positive definite, $\flat_p$ is an isomorphism and its inverse sharp is smooth, so
$$\sharp\circ\flat=\mathrm{id}_{TM},\qquad \flat\circ\sharp=\mathrm{id}_{T^*M}.$$
Both maps are natural under isometries: if $F:(M,g)\to(N,h)$ is an isometry then $F_*(v^\flat)=(F_*v)^\flat$. In particular the squared norm is preserved when indices are raised or lowered.

**Proof sketch.** If $v^\flat=0$, then $g_p(v,v)=0$, so positive definiteness forces $v=0$. Thus $\flat_p$ is injective between spaces of the same dimension $n$ and is an isomorphism. Its coordinate matrix is $(g_{ij})$, which is invertible with inverse $(g^{ij})$ because $\det(g_{ij})>0$. Smoothness follows because the entries of the inverse are smooth rational functions of $g_{ij}$ with nonzero determinant. Naturality follows from $g(v,w)=\alpha(w)$ under an isometry.

## Worked example

On $\mathbb R^2$ let $g=\operatorname{diag}(2,3)$ and $v=(4,5)=4\partial_x+5\partial_y$. Lowering indices gives
$$v^\flat=(2\cdot4,3\cdot5)=(8,15).$$
Raising indices again with $g^{-1}=\operatorname{diag}(1/2,1/3)$ gives
$$(v^\flat)^\sharp=\left(\frac82,\frac{15}{3}\right)=(4,5)=v.$$
For $f(x,y)=x^2+y^2$, $df=(2x,2y)$, so the gradient in this metric is $(x/2,y/3)$.

## Counterexample

If $g=\operatorname{diag}(1,0)$ then the nonzero vector $v=(0,1)$ has $v^\flat=0$. Thus $\flat$ is not injective and has no inverse, so sharp cannot be defined. A Lorentzian metric $\operatorname{diag}(1,-1)$ is nondegenerate and gives an isomorphism, but it can assign negative or zero squared length to nonzero vectors.

## Common misconceptions

One must not divide componentwise by $g_{ii}$ when the metric matrix is not diagonal; the full inverse matrix $g^{ij}$ is needed. Also, the gradient raises indices using $g^{-1}$ while $df$ lowers them; they are not the same coordinate tuple.

## Related concepts

Builds on Riemannian metrics. It is used in geodesic equations, normal coordinates and curvature tensors with raised and lowered indices.
