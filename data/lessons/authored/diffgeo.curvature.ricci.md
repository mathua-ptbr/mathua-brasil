# Ricci curvature

Ricci curvature is the trace of the curvature endomorphism and is a symmetric bilinear form. It averages sectional curvatures over planes containing a vector and appears in volume and diameter comparisons.

## Definition

On a Riemannian manifold $(M,g)$ with curvature tensor $R$, the Ricci curvature is the symmetric $(0,2)$-tensor
$$\operatorname{Ric}(X,Y)=\operatorname{tr}(Z\mapsto R(Z,X)Y).$$
In an orthonormal frame $e_1,\dots,e_n$ at $p$,
$$\operatorname{Ric}(e_i,e_j)=\sum_{k=1}^n\langle R(e_k,e_i)e_j,e_k\rangle.$$
In local coordinates $R_{ij}=\sum_k R^k{}_{ikj}$ with the curvature convention fixed in the tensor lesson. A manifold is Einstein if $\operatorname{Ric}=\lambda g$ for a constant $\lambda$.

## Theorem and proof

**Theorem.** Ricci curvature is a symmetric $(0,2)$-tensor. For a unit vector $v$,
$$\operatorname{Ric}(v,v)=\sum_{k=1}^{n-1}K(v,e_k)$$
where $v,e_1,\dots,e_{n-1}$ is an orthonormal frame. In constant sectional curvature $K$ on an $n$-manifold,
$$\operatorname{Ric}=(n-1)K\,g.$$
In dimension two $\operatorname{Ric}=K g$. The contracted second Bianchi identity gives $\operatorname{div}\operatorname{Ric}=\frac12 dS$.

**Proof sketch.** The trace definition is coordinate-free and linear in $X,Y$. Skew-symmetry of $R$ in its first two arguments and the algebraic Bianchi identity imply $\operatorname{Ric}(X,Y)=\operatorname{Ric}(Y,X)$. Choosing an orthonormal basis with $v=e_1$, each term in the trace is the sectional curvature of the plane $\operatorname{span}\{v,e_k\}$; summing over $k=2,\dots,n$ gives the displayed sum. For constant curvature plug $R(X,Y)Z=K(\langle Y,Z\rangle X-\langle X,Z\rangle Y)$ into the trace: only the index matching the contraction survives and gives $(n-1)K$. In dimension two there is one 2-plane, so $\operatorname{Ric}=K g$. Contracting the differential Bianchi identity and using pair symmetry yields the divergence identity.

## Worked example

On a round sphere $S^4$ of radius 1 the sectional curvature is $K=1$. For a unit tangent vector $v$ and an orthonormal completion $v,e_2,e_3,e_4$,
$$\operatorname{Ric}(v,v)=K(v,e_2)+K(v,e_3)+K(v,e_4)=3\cdot1=3.$$
Indeed $(n-1)K=(4-1)\cdot1=3$. On a round sphere of radius $R=2$ in dimension 3, the Ricci value is $(3-1)/R^2=2/4=1/2$ on every unit vector.

## Counterexample

The product manifold $S^2\times\mathbb R$ has positive Ricci curvature in the sphere directions and zero Ricci curvature in the $\mathbb R$ direction. Thus it is not Einstein, and knowing only scalar curvature does not determine $\operatorname{Ric}(v,v)$ for a particular direction. In dimension $n\ge3$ there are metrics with zero Ricci curvature but nonzero sectional curvature, built from Weyl curvature in higher dimensions.

## Common misconceptions

Ricci curvature on a unit vector is not a single sectional curvature; it is a sum of $n-1$ sectional curvatures. Also, a manifold of positive scalar curvature can have negative Ricci or negative sectional curvature in some directions, so scalar positivity does not imply Ricci positivity.

## Related concepts

Builds on the curvature tensor and sectional curvature. It leads to scalar curvature, Bianchi identities, comparison theorems and Einstein geometry.
