# Singular curves and geometric genus

Singular plane curves have arithmetic genus fixed by their degree, but their geometric genus is smaller because singularities consume genus. Each singularity contributes a delta invariant measuring the defect between the local ring and its normalization. Subtracting the total delta invariant from the arithmetic genus recovers the genus of the smooth normalization, and the number of branches records how the singular point separates locally.

## Definitions and hypotheses

Let $C=V_h(F)\subset\mathbb{P}^2_k$ be an irreducible reduced plane curve of degree $d\ge1$ over an algebraically closed field. Its arithmetic genus is
$$p_a(C)=\frac{(d-1)(d-2)}{2}.$$
Let $\nu:C^\nu\to C$ be the normalization. The geometric genus is $g(C)=g(C^\nu)$, the genus of the smooth projective normalized curve.

**Definition.** At a singular point $P\in C$ the delta invariant is
$$\delta_P=\dim_k\bigl(\widetilde{\mathcal{O}}_{C,P}/\mathcal{O}_{C,P}\bigr),$$
where $\widetilde{\mathcal{O}}_{C,P}$ is the normalization of the local ring. Equivalently $2\delta_P$ is the drop in vector-space dimension between the local ring and its integral closure. The total delta invariant is $\delta(C)=\sum_{P\in C_{\mathrm{sing}}}\delta_P$, and
$$g(C)=p_a(C)-\delta(C).$$

## Theorem and proof

**Theorem.** Let $C$ be an irreducible reduced plane projective curve of degree $d$ over an algebraically closed field. Then its geometric genus satisfies
$$g(C)=\frac{(d-1)(d-2)}{2}-\sum_{P\in C_{\mathrm{sing}}}\delta_P.$$
In particular $g(C)\ge0$. For an ordinary $m$-fold singular point with $m$ distinct smooth branches meeting transversely, $\delta_P=\binom{m}{2}$. For a node with two transverse branches $\delta_P=1$; for an ordinary cusp with one branch and multiplicity two $\delta_P=1$.

**Proof sketch.** The normalization $\nu:C^\nu\to C$ is finite and birational. For any coherent sheaf on $C$, the Euler characteristic changes under normalization by the sum of the local defects $\delta_P$, because $\nu_*\mathcal{O}_{C^\nu}/\mathcal{O}_C$ is a skyscraper sheaf supported at the singular points whose stalk length is $\delta_P$. Thus $\chi(\mathcal{O}_{C^\nu})=\chi(\mathcal{O}_C)-\sum_P\delta_P$. Since $1-\chi(\mathcal{O}_{C^\nu})=g(C)$ and $1-\chi(\mathcal{O}_C)=p_a(C)$, rearranging gives $g(C)=p_a(C)-\delta(C)$. At an ordinary $m$-fold point the local branches are smooth with distinct tangents, so the normalization has $m$ branches and a direct computation in the completed local ring gives $\delta_P=m(m-1)/2$. This derivation explains why singularity complexity reduces geometric genus.

The formula is practical: compute the arithmetic genus from the degree, locate all singular points, compute each delta invariant from branches and intersection multiplicities and subtract.

## Worked example and failure modes

**Worked example.** Let $C\subset\mathbb{P}^2_k$ be an irreducible quartic curve of degree 4 with exactly one ordinary node and no other singularities. Its arithmetic genus is
$$p_a(C)=\frac{(4-1)(4-2)}{2}=3.$$
A node has two transverse smooth branches, so its delta invariant is $\delta=1$. Hence the geometric genus is $g(C)=3-1=2$. The normalization $C^\nu$ of the quartic is a smooth projective curve of genus two, and the normalization map separates the two branches of the node into two distinct points of $C^\nu$ lying over the node.

**Counterexample.** A plane cubic with a cusp $C=V(y^2z-x^3)$ has arithmetic genus $p_a=(3-1)(3-2)/2=1$. The cusp has one branch and delta invariant $\delta=1$, so $g(C)=1-1=0$. Thus a singular cubic can have geometric genus zero even though its degree is three, and its normalization is $\mathbb{P}^1$. Treating the arithmetic genus as the geometric genus would incorrectly conclude that the cusp curve is elliptic.

**Common mistake.** Students often locate singularities only in an affine chart and forget singular points at infinity, which also contribute delta invariants to the total. Another error is to subtract the number of singular points instead of the sum of their delta invariants: a high-multiplicity singularity or a singularity with several branches can have delta greater than one. The formula uses the invariant delta, not the count of singular points.

## Related concepts

This lesson builds on genus, singularities, normalization and multiplicity. It completes the curve chapter and supports resolution of plane singularities and the study of rational and elliptic models.
