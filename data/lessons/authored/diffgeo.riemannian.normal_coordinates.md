# Normal coordinates and Gauss lemma

Normal coordinates identify a neighborhood of a point with a ball in the tangent space via the exponential map. They make the metric Euclidean at the origin and kill first derivatives of the metric there.

## Definition

Choose an orthonormal basis $e_1,\dots,e_n$ of $T_pM$ and define normal coordinates by
$$\varphi(x^1,\dots,x^n)=\exp_p\left(\sum_{i=1}^n x^i e_i\right).$$
In these coordinates $x(p)=0$, $g_{ij}(0)=\delta_{ij}$ and the coordinate lines through 0 are geodesics. Equivalently $\partial_kg_{ij}(0)=0$ for all $i,j,k$, so all Christoffel symbols vanish at the origin. The coordinates are valid on a ball of radius smaller than the injectivity radius at $p$.

## Theorem and proof

**Theorem.** In normal coordinates at $p$, $g_{ij}(0)=\delta_{ij}$ and $\partial_kg_{ij}(0)=0$. Gauss's lemma says that for $v\in T_pM$ and $w\in T_pM$, the radial vector field $\partial_r$ along the geodesic $t\mapsto\exp_p(tv)$ is orthogonal to the geodesic spheres, so $g(\partial_r,w)=g(v,w)$ after parallel identification. The second-order expansion is
$$g_{ij}(x)=\delta_{ij}-\frac13\sum_{k,l}R_{ikjl}(0)x^kx^l+O(|x|^3).$$

**Proof sketch.** The identity $g_{ij}(0)=\delta_{ij}$ follows from the derivative of $\exp_p$ at 0 being the identity on the chosen orthonormal basis. The vanishing of first derivatives follows because the Christoffel symbols vanish in normal coordinates at the origin, and $\Gamma^k_{ij}=\frac12g^{kl}(\partial_ig_{jl}+\partial_jg_{il}-\partial_lg_{ij})$ plus symmetry imply these derivatives vanish. Gauss's lemma is proved by considering the variation of a radial geodesic and differentiating the squared distance; the variation field is a Jacobi field, and its radial inner product is constant, with value $g(v,w)$ at 0. Expanding the metric in normal coordinates and using the symmetries of the curvature tensor yields the second-order term.

## Worked example

In normal coordinates at the origin, the squared geodesic distance of a point with coordinates $(3,4)$ is $3^2+4^2=25$, so its distance from the origin is 5. On a round sphere of radius 1, geodesic circles satisfy $C(r)=2\pi\sin r=2\pi r-\frac{\pi}{3}r^3+\cdots$, showing the cubic curvature correction in normal coordinates.

## Counterexample

Consider polar coordinates on $\mathbb R^2$ at the point $(r,\theta)=(1,0)$. The metric at that point is $\operatorname{diag}(1,1)$ when evaluated there, but $\partial_rg_{\theta\theta}=2r=2\ne0$. Thus the metric equals the identity at the point without these coordinates being normal coordinates; first derivatives must vanish too.

## Common misconceptions

Normal coordinates do not make the metric Euclidean in a whole neighborhood; they only make $g=\delta$ at the origin and kill its first derivatives there. Curvature appears in the second-order term. Also, normal coordinates are usually only local and cannot be used past the cut locus.

## Related concepts

Builds on the exponential map and Riemannian metrics. It is used in Jacobi fields, curvature expansions and the Hopf-Rinow theorem.
