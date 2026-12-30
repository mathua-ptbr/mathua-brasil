# Second fundamental form

The second fundamental form measures how an immersed submanifold bends inside an ambient manifold. Together with the intrinsic curvature it obeys the Gauss equation.

## Definition

Let $f:\Sigma^k\to M^n$ be an isometric immersion with unit normal $\nu$ in the hypersurface case $n=k+1$. The shape operator is $S(X)=-\nabla^M_X\nu$ for tangent fields $X$, and the second fundamental form is
$$\mathrm{II}(X,Y)=\langle\nabla^M_XY-\nabla^\Sigma_XY,\nu\rangle=\langle S(X),Y\rangle.$$
The Gauss formula decomposes $\nabla^M_XY=\nabla^\Sigma_XY+\mathrm{II}(X,Y)\nu$. Principal curvatures are the eigenvalues of $S$. Mean curvature is $H=\frac1k\operatorname{tr}S$ and for a surface in $\mathbb R^3$ the Gaussian curvature is $K=\det S=k_1k_2$. In codimension greater than one, $\mathrm{II}$ is normal-bundle-valued and there is no single scalar shape operator.

## Theorem and proof

**Theorem.** Gauss equation: for tangent vectors $X,Y,Z,W$ on an immersed submanifold,
$$\langle R^M(X,Y)Z,W\rangle=\langle R^\Sigma(X,Y)Z,W\rangle+\langle\mathrm{II}(X,Z),\mathrm{II}(Y,W)\rangle-\langle\mathrm{II}(X,W),\mathrm{II}(Y,Z)\rangle.$$
For a surface in $\mathbb R^3$ this reduces to the Theorema Egregium $K_\Sigma=\det S=k_1k_2$. Choosing the opposite unit normal replaces $S$ by $-S$, leaves Gaussian curvature unchanged and changes the sign of mean curvature.

**Proof sketch.** Insert the Gauss formula into the definition of the ambient curvature $R^M(X,Y)Z$ and separate the tangential and normal parts. Tangential terms give the intrinsic curvature plus quadratic terms in $\mathrm{II}$ from the normal parts of the covariant derivatives; normal terms give the Codazzi equation. Differentiating $\langle X,\nu\rangle=0$ gives $\langle\nabla^M_X\nu,Y\rangle=-\langle\nu,\nabla^M_XY\rangle=-\mathrm{II}(X,Y)$, which identifies $S$ with $\mathrm{II}$ via the metric. In codimension one the normal line is one-dimensional, so the normal component is a scalar and the quadratic expression reduces to the determinant of $S$ in the tangent 2-plane. Replacing $\nu$ by $-\nu$ flips every entry of $\mathrm{II}$ and $S$.

## Worked example

Consider the paraboloid $z=x^2+y^2$ at the origin with upward unit normal. The graph has first derivatives zero at $(0,0)$ and Hessian $\operatorname{diag}(2,2)$, so the second fundamental form at the origin has matrix $\operatorname{diag}(2,2)$. Hence $k_1=k_2=2$, Gaussian curvature $K=2\cdot2=4$, mean curvature $H=(2+2)/2=2$, and the trace of the shape operator is 4.

## Counterexample

The saddle $z=xy$ at the origin has principal curvatures 1 and $-1$. Its Gaussian curvature is $K=-1$ and its mean curvature is $H=0$, illustrating a minimal surface that is not flat. A curve in $\mathbb R^3$ has codimension two and its second fundamental form is vector-valued in the normal plane, so no single scalar principal curvature formula applies.

## Common misconceptions

The second fundamental form is not an intrinsic tensor of the submanifold; it changes under bending the submanifold in the ambient space. Choosing the opposite normal changes the sign of $\mathrm{II}$ and mean curvature for a surface in $\mathbb R^3$, while Gaussian curvature is invariant because $\det(-S)=\det S$ in dimension two.

## Related concepts

Builds on immersions and submersions and Riemannian metrics. It leads to minimal submanifolds, Gauss-Bonnet and the Codazzi and Gauss equations.
