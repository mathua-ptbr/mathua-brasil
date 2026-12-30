# Comparison theorems and Bonnet-Myers

Comparison theorems bound the behavior of geodesics, Jacobi fields and volumes in terms of curvature bounds. Bonnet-Myers turns a positive Ricci lower bound and completeness into a diameter bound and compactness.

## Definition

Let $(M,g)$ be a complete connected Riemannian manifold. A Ricci lower bound has the form $\operatorname{Ric}(v,v)\ge(n-1)K$ for every unit tangent vector $v$, with $K>0$ a constant. A sectional curvature upper bound has the form $K(P)\le K_0$ for every tangent 2-plane. The model space of constant sectional curvature $K$ is the sphere of radius $1/\sqrt K$ when $K>0$, Euclidean space when $K=0$ and hyperbolic space when $K<0$. For $K>0$, the Bonnet-Myers diameter bound is $\pi/\sqrt K$.

## Theorem and proof

**Theorem.** Bonnet-Myers theorem: if $(M,g)$ is complete and connected of dimension $n\ge2$ and $\operatorname{Ric}(v,v)\ge(n-1)K>0$ for every unit vector $v$, then $M$ is compact, its fundamental group is finite and
$$\operatorname{diam}(M)\le\frac{\pi}{\sqrt K}.$$
Rauch comparison theorem: if sectional curvatures are at least $K$ along a geodesic, then a Jacobi field with $J(0)=0$ has norm at most the norm of the corresponding Jacobi field in the model space of constant curvature $K$; if sectional curvatures are at most $K$, the reverse bound holds. A sectional upper bound $K_0>0$ gives a lower bound $\pi/\sqrt{K_0}$ on the first conjugate distance along any geodesic.

**Proof sketch.** For Bonnet-Myers, suppose a minimizing geodesic $\gamma:[0,L]$ has length $L>\pi/\sqrt K$. Choose parallel normal vector fields $E_i$ along $\gamma$ and variations with support in the interior using functions $V_i=\sin(\pi t/L)E_i$. Summing the second variation (index form) over $i=1,\dots,n-1$ gives
$$I(V,V)=\int_0^L\left(\sum_i|V_i'|^2-\sum_i\langle R(V_i,\gamma')\gamma',V_i\rangle\right)dt.$$
Using the Ricci lower bound and the explicit sine functions makes this strictly negative when $L>\pi/\sqrt K$, contradicting minimality of $\gamma$. Hence every minimizing geodesic has length at most $\pi/\sqrt K$, which bounds diameter and makes $M$ compact by Hopf-Rinow. For Rauch comparison, write the Jacobi equation in a parallel frame as $J''+R_\gamma J=0$ and compare the matrix curvature operator along the geodesic with the constant-curvature model operator using Sturm comparison; the first zero of a model solution bounds the first conjugate point and norm growth on either side of the model curvature.

## Worked example

Let $M$ be a complete $n$-manifold with $\operatorname{Ric}(v,v)\ge(n-1)/9$ for every unit vector. Then $K=1/9$, so $\sqrt K=1/3$ and
$$\operatorname{diam}(M)\le\frac{\pi}{1/3}=3\pi.$$
The round sphere of radius 3 attains equality with diameter $3\pi$. For a sectional upper bound $K\le1/4$, the first conjugate distance along any geodesic is at least $\pi/\sqrt{1/4}=2\pi$.

## Counterexample

The flat torus is complete with $\operatorname{Ric}=0$ and has arbitrarily large diameter after scaling the lattice, so a positive Ricci lower bound cannot be dropped and a nonpositive lower bound gives no finite diameter bound. An incomplete manifold with positive curvature can also have bounded diameter but fails the completeness hypothesis needed for the Bonnet-Myers argument.

## Common misconceptions

Bonnet-Myers assumes a lower bound on Ricci curvature, which is weaker than a sectional curvature lower bound; a sectional bound implies the Ricci bound by summing $n-1$ planar curvatures. The constant is $\pi/\sqrt K$, not $\pi/K$, and equality is attained only by the round sphere of radius $1/\sqrt K$.

## Related concepts

Builds on Jacobi fields, Ricci curvature and compactness. It leads to Myers' theorem, sphere theorems and Cheeger-Gromoll splitting theory.
