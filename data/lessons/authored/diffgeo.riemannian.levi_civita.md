# Levi-Civita connection

The Levi-Civita connection is the unique connection compatible with a Riemannian metric and symmetric in its lower indices. Its local coefficients are the Christoffel symbols.

## Definition

An affine connection $\nabla$ assigns to vector fields $X,Y$ a vector field $\nabla_XY$ such that
$$\nabla_{fX+gY}Z=f\nabla_XZ+g\nabla_YZ,\qquad \nabla_X(fY+Z)=X(f)Y+f\nabla_XY+\nabla_XZ.$$
The Levi-Civita connection of $(M,g)$ is the unique connection with zero torsion,
$$\nabla_XY-\nabla_YX=[X,Y],$$
and metric compatibility,
$$X\,g(Y,Z)=g(\nabla_XY,Z)+g(Y,\nabla_XZ).$$
In local coordinates $\nabla_{\partial_i}\partial_j=\sum_k\Gamma^k_{ij}\partial_k$ with
$$\Gamma^k_{ij}=\frac12\sum_{l=1}^n g^{kl}\left(\frac{\partial g_{jl}}{\partial x^i}+\frac{\partial g_{il}}{\partial x^j}-\frac{\partial g_{ij}}{\partial x^l}\right).$$

## Theorem and proof

**Theorem.** On every Riemannian manifold there exists exactly one Levi-Civita connection. Its Christoffel symbols are symmetric in the lower pair and determine the connection in coordinates. In Cartesian coordinates on Euclidean space all Christoffel symbols vanish; in curvilinear coordinates they may be nonzero even when curvature vanishes.

**Proof sketch.** Assume a torsion-free metric-compatible connection exists. Differentiate the three pairings $g(Y,Z)$, $g(Z,X)$ and $g(X,Y)$ in the Koszul combination
$$Xg(Y,Z)+Yg(Z,X)-Zg(X,Y)$$
and use metric compatibility plus torsion-freeness to solve for $2g(\nabla_XY,Z)$. This determines $\nabla_XY$ uniquely because $g$ is nondegenerate. Conversely define $\nabla$ from the resulting Koszul formula; the Leibniz rules and symmetry follow directly, and differentiating $g$ recovers metric compatibility. In coordinates the formula is the stated Christoffel expression, and positive definiteness gives the inverse metric.

## Worked example

On the Euclidean plane in polar coordinates $g=dr^2+r^2d\theta^2$, so $g_{rr}=1$, $g_{\theta\theta}=r^2$ and $g_{r\theta}=0$. The inverse has $g^{rr}=1$ and $g^{\theta\theta}=1/r^2$. Then
$$\Gamma^r_{\theta\theta}=\frac12g^{rr}\left(0+0-\frac{\partial r^2}{\partial r}\right)=\frac12(-2r)=-r,$$
and
$$\Gamma^\theta_{r\theta}=\frac12g^{\theta\theta}\frac{\partial g_{\theta\theta}}{\partial r}=\frac12\frac{2r}{r^2}=\frac1r.$$
At $r=3$ these values are $-3$ and $1/3$. All other Christoffel symbols vanish.

## Counterexample

Using only coordinate partial derivatives in polar coordinates gives a connection that is not metric-compatible: differentiating the constant Euclidean metric in polar coordinates yields nonzero terms that the ordinary partial derivative misses. A connection with $\Gamma^k_{ij}\ne\Gamma^k_{ji}$ has nonzero torsion and is not the Levi-Civita connection.

## Common misconceptions

Christoffel symbols are not tensor components; they vanish in Cartesian coordinates but not in polar coordinates on the same flat plane. Also, vanishing Christoffel symbols at one point does not imply the connection is flat nearby, because derivatives of the symbols encode curvature.

## Related concepts

Builds on Riemannian metrics. It is used for parallel transport, geodesics, normal coordinates and the Riemann curvature tensor.
