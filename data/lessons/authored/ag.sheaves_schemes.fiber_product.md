# Fiber products of schemes

Fiber products glue two schemes over a common base and encode intersections, fibers and base change in a single construction. For affine schemes they correspond to tensor products of rings, so geometry over a base becomes algebra over the base ring. Fibers of morphisms are special fiber products, and they can be empty or nonreduced even when the source and target are smooth.

## Definitions and hypotheses

Let $f:X\to S$ and $g:Y\to S$ be morphisms of schemes. Their fiber product is a scheme $X\times_S Y$ equipped with projections $p:X\times_S Y\to X$ and $q:X\times_S Y\to Y$ satisfying $f\circ p=g\circ q$ and the universal property: for every scheme $T$ there is a bijection
$$\operatorname{Hom}_S(T,X\times_S Y)\cong\operatorname{Hom}_S(T,X)\times\operatorname{Hom}_S(T,Y).$$
For affine schemes $\operatorname{Spec}A\to\operatorname{Spec}R$ and $\operatorname{Spec}B\to\operatorname{Spec}R$, the fiber product is
$$\operatorname{Spec}A\times_{\operatorname{Spec}R}\operatorname{Spec}B\cong\operatorname{Spec}(A\otimes_R B).$$

**Definition.** The fiber of a morphism $f:X\to S$ over a point $s\in S$ is the base change $X_s=X\times_S\operatorname{Spec}\kappa(s)$, where $\kappa(s)=\mathcal{O}_{S,s}/\mathfrak{m}_s$ is the residue field. The diagonal morphism $\Delta_{X/S}:X\to X\times_S X$ is the unique morphism whose two projections are the identity, and $X$ is separated over $S$ when $\Delta$ is a closed immersion.

## Theorem and proof

**Theorem.** Let $X,Y,S$ be schemes with morphisms $X\to S$ and $Y\to S$. Then the fiber product $X\times_S Y$ exists and is unique up to unique isomorphism. Its functor of points is the fibre product of functors. If $X=\operatorname{Spec}A$ and $Y=\operatorname{Spec}B$ are affine over $S=\operatorname{Spec}R$, then $X\times_S Y=\operatorname{Spec}(A\otimes_R B)$. For a field extension $K/k$ and a $k$-scheme $X$, base change is $X_K=X\times_{\operatorname{Spec}k}\operatorname{Spec}K$, and rational points of X over K correspond to morphisms $\operatorname{Spec}K\to X$.

**Proof sketch.** The tensor product $A\otimes_R B$ has the universal property of a coproduct in the category of commutative $R$-algebras: an $R$-algebra map $A\otimes_R B\to C$ is the same as a pair of $R$-algebra maps $A\to C$ and $B\to C$ agreeing on $R$. Applying the anti-equivalence between affine schemes and rings turns this into the universal property of the fiber product. For general schemes, cover $S$ by affine opens $W_i$, cover the preimages by affine opens $U_{ij}$ and $V_{ik}$ and glue the affine fiber products $\operatorname{Spec}(A_{ij}\otimes_{\mathcal{O}_S(W_i)}B_{ik})$ along overlaps; compatibility follows from uniqueness of tensor products and the sheaf gluing of morphisms. This derivation shows that existence of fiber products reduces to affine tensor products and gluing. For the fiber over a point $s$, the tensor product uses the residue field $\kappa(s)$, which can be extracted from the stalk at $s$.

## Worked example and failure modes

**Worked example.** Let $k=\mathbb{F}_q$. The affine line over $k$ is $\mathbb{A}^1_k=\operatorname{Spec}k[x]$ and the affine plane is $\operatorname{Spec}k[x,y]$. Their fiber product over $\operatorname{Spec}k$ is
$$\operatorname{Spec}k[x]\times_{\operatorname{Spec}k}\operatorname{Spec}k[y]\cong\operatorname{Spec}(k[x]\otimes_k k[y])\cong\operatorname{Spec}k[x,y]=\mathbb{A}^2_k.$$
The rational points satisfy $q$ choices for the first coordinate times $q$ choices for the second, giving $q^2$ points, matching the product of point counts $q\cdot q$.

**Counterexample.** The fiber product over a base can be empty even when both factors have points. Take $\operatorname{Spec}\mathbb{Q}\to\operatorname{Spec}\mathbb{Z}$ and $\operatorname{Spec}\mathbb{F}_p\to\operatorname{Spec}\mathbb{Z}$. Then
$$\operatorname{Spec}\mathbb{Q}\times_{\operatorname{Spec}\mathbb{Z}}\operatorname{Spec}\mathbb{F}_p\cong\operatorname{Spec}(\mathbb{Q}\otimes_{\mathbb{Z}}\mathbb{F}_p)=\operatorname{Spec}0=\emptyset,$$
because in $\mathbb{Q}\otimes_{\mathbb{Z}}\mathbb{F}_p$ one has $1\otimes1=(p\cdot(1/p))\otimes1=(1/p)\otimes(p\cdot1)=(1/p)\otimes0=0$. Thus no prime of $\mathbb{Z}$ sits simultaneously over characteristic zero and characteristic $p$.

**Common mistake.** Students often assume the fiber over a point is just the set-theoretic preimage or that it is always reduced. The morphism $\mathbb{A}^1_k\to\mathbb{A}^1_k$ given by $x\mapsto x^2$ has fiber over 0 equal to $\operatorname{Spec}k[x]/(x^2)$, a nonreduced double point even though the source is smooth. Scheme-theoretic fibers require tensor products with residue fields and preserve nilpotent information that ordinary point preimages discard.

## Related concepts

This lesson builds on spectra, schemes and category-theoretic pullbacks. It underpins base change, separatedness, fibers of morphisms, coherent sheaves under base change and sheaf cohomology.
