# Blowing up and exceptional divisors

Blowing up replaces a point or a subvariety by the space of directions pointing toward it, creating an exceptional divisor that records limiting tangent information. It is the basic modification used to resolve indeterminacy of rational maps and to separate branches of singular curves. Away from the center the blowup is an isomorphism, while over the center the new exceptional locus has positive codimension one geometry.

## Definitions and hypotheses

Let $k$ be a field and consider affine $n$-space $\mathbb{A}^n_k$ with coordinates $x_1,\dots,x_n$. The blowup of $\mathbb{A}^n_k$ at the origin is the closure in $\mathbb{A}^n_k\times\mathbb{P}^{n-1}_k$ of the graph of the rational map
$$\pi_1:\mathbb{A}^n_k\dashrightarrow\mathbb{P}^{n-1}_k,\qquad (x_1,\dots,x_n)\mapsto[x_1:\dots:x_n].$$
It is described by the equations $x_i y_j-x_j y_i=0$ for all $i,j$, where $y_1,\dots,y_n$ are homogeneous coordinates on $\mathbb{P}^{n-1}_k$.

**Definition.** The blowup is covered by $n$ standard affine charts $U_i$ where $y_i\neq0$. In $U_i$ one sets $u_j=x_j/x_i$ for $j\neq i$, so the chart is isomorphic to $\mathbb{A}^n_k$ with coordinates $x_i,u_j$. The exceptional divisor is the inverse image of the origin, $E=\{x_i=0\text{ in every chart}\}$, and is isomorphic to $\mathbb{P}^{n-1}_k$. The morphism $\pi:\operatorname{Bl}_0\mathbb{A}^n_k\to\mathbb{A}^n_k$ is the projection $(x,y)\mapsto x$.

## Theorem and proof

**Theorem.** Blowing up the origin in $\mathbb{A}^n_k$ produces a smooth variety $\operatorname{Bl}_0\mathbb{A}^n_k$ covered by $n$ affine charts, and the projection $\pi$ is an isomorphism over $\mathbb{A}^n_k\setminus\{0\}$. The exceptional divisor $E\cong\mathbb{P}^{n-1}_k$ is a smooth divisor with normal bundle $\mathcal{O}_{\mathbb{P}^{n-1}}(-1)$ when defined as the tautological line bundle, and the restriction of $\pi$ to $E$ is the constant map to the origin. For an irreducible curve $C\subset\mathbb{A}^n_k$ through the origin of multiplicity $m$, the strict transform $\widetilde{C}$ meets $E$ in points counting the distinct tangent directions with total intersection number $m$.

**Proof sketch.** On the chart $U_i$ the equations $x_j=x_i u_j$ and $y_j/y_i=u_j$ solve the incidence equations and identify the chart with polynomial coordinates $x_i,u_j$. This proves smoothness and the affine chart cover. If $x\neq0$ then $[x]\in\mathbb{P}^{n-1}$ is uniquely determined, so $\pi$ is an isomorphism outside the origin. Over $x=0$ the equations impose no constraint on $y$, so the fiber is all of $\mathbb{P}^{n-1}$, which is $E$. For a curve parameterized by $t\mapsto x(t)$ with leading terms $t^{\alpha} v$ and order $\alpha$, the direction map $[x(t)]$ tends to $[v]$, and the strict transform coordinates $x_i$ vanish to the multiplicity order. This derivation explains how the exceptional fiber stores the tangent cone of the center.

## Worked example and failure modes

**Worked example.** Blow up the cusp $C=V(y^2-x^3)$ at the origin in $\mathbb{A}^2_k$. In the chart $U_x$ with $y=xv$ the total transform of the equation is
$$x^2v^2-x^3=x^2(v^2-x)=0.$$
The exceptional divisor $x=0$ appears with multiplicity two, and the strict transform is $v^2-x=0$, which is smooth. The strict transform meets $E=\{x=0\}$ where $v^2=0$, a single point with multiplicity two. Thus one blowup resolves the cusp singularity and replaces the singular point by a unique point on the exceptional curve.

**Counterexample.** The blowup of $\mathbb{A}^2_k$ at the origin is not isomorphic to $\mathbb{A}^2_k$. Its fiber over the origin is the projective line $E\cong\mathbb{P}^1_k$ containing infinitely many points over an infinite field, whereas a morphism that is an isomorphism over the origin would have a single preimage point. Also the blowup is not affine, since $E$ is a complete curve inside it. Thus a birational modification can change the variety substantially at the center.

**Common mistake.** A frequent misconception is that the exceptional divisor of the blowup at a point is a point or that the blowup simply deletes the singular point. In dimension two the exceptional divisor is a projective line, and in general dimension $n$ it is projective $(n-1)$-space. After blowing up, the singular point is replaced by an entire projective space of directions, while the strict transform retains the limiting behavior of branches.

## Related concepts

This lesson builds on rational maps, affine varieties and projective spaces. It supports resolution of singularities, intersection multiplicities and birational geometry of surfaces.
