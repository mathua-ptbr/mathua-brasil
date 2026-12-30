# Riemannian metrics

A Riemannian metric gives each tangent space a smoothly varying inner product. It produces intrinsic lengths, angles, volumes and gradients without a global coordinate system.

## Definition

Let $M$ be a smooth $n$-manifold. A Riemannian metric is a smooth symmetric $(0,2)$-tensor field $g$ such that $g_p(v,v)>0$ for every $p\in M$ and every nonzero $v\in T_pM$. In local coordinates
$$g=\sum_{i,j=1}^n g_{ij}(x)\,dx^i\otimes dx^j,$$
where $g_{ij}=g_{ji}$ are smooth and the matrix $(g_{ij})$ is positive definite at every point. The inverse matrix is written $g^{ij}$. A Riemannian manifold is a pair $(M,g)$. The pullback $f^*g$ of a Riemannian metric along an immersion is again positive definite.

## Theorem and proof

**Theorem.** Every smooth manifold admits a Riemannian metric. Given an atlas and a subordinate smooth partition of unity $\{\rho_\alpha\}$,
$$g=\sum_\alpha\rho_\alpha\,\varphi_\alpha^*(g_{\mathrm{Eucl}})$$
is smooth, symmetric and positive definite. Isometries preserve the metric and therefore preserve all lengths and angles.

**Proof sketch.** On each chart $U_\alpha$ the Euclidean metric is positive definite, so its pullback under $\varphi_\alpha$ is smooth and positive definite. Multiply by a nonnegative bump function supported in $U_\alpha$ and sum over a locally finite refinement. Local finiteness makes the sum smooth. Symmetry is preserved term by term. At any point at least one weight is positive and every term is positive semidefinite, so for $v\ne0$ the sum is a sum of nonnegative numbers with at least one strictly positive summand.

## Worked example

On $\mathbb R^2$ take $g=4\,dx^2+9\,dy^2$. For $v=(3,1)$,
$$g(v,v)=4\cdot3^2+9\cdot1^2=36+9=45.$$
So the Riemannian length of $v$ is $\sqrt{45}=3\sqrt5$. On $S^2$ of radius $R$ the round metric in spherical coordinates is $g=R^2(d\theta^2+\sin^2\theta\,d\phi^2)$. At the equator $\theta=\pi/2$ the matrix is $\operatorname{diag}(R^2,R^2)$, so $\partial_\phi$ has speed $R$.

## Counterexample

The form $g=\operatorname{diag}(1,-1)$ is symmetric and nondegenerate, but $g((0,1),(0,1))=-1<0$, so it is Lorentzian rather than Riemannian. The degenerate form $\operatorname{diag}(1,0)$ is only semidefinite and vanishes on the nonzero vector $(0,1)$.

## Common misconceptions

Symmetry and nondegeneracy alone are not enough; positive definiteness at every point is required. Also, the components $g_{ij}$ need not be constant: in polar coordinates $g_{\theta\theta}=r^2$ varies with $r$. Checking the matrix at a single point is insufficient.

## Related concepts

Builds on the cotangent bundle and bilinear forms. It leads to musical isomorphisms, length and distance, the Levi-Civita connection and curvature.
