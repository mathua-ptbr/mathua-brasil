# Sheaves and gluing

A sheaf is a presheaf whose local sections determine global sections and whose compatible local sections always glue uniquely. The sheaf axiom formalizes the idea that local data can be assembled without ambiguity. Important sheaves in geometry include the sheaf of regular functions on a variety, constant sheaves and skyscraper sheaves supported at a point.

## Definitions and hypotheses

Let $X$ be a topological space. A sheaf of sets (or abelian groups or rings) is a presheaf $\mathcal{F}$ such that for every open cover $U=\bigcup_{i\in I}U_i$:
1. Locality: if $s,t\in\mathcal{F}(U)$ satisfy $s|_{U_i}=t|_{U_i}$ for all $i$, then $s=t$.
2. Gluing: if $s_i\in\mathcal{F}(U_i)$ with $s_i|_{U_i\cap U_j}=s_j|_{U_i\cap U_j}$ for all $i,j$, then there exists a unique $s\in\mathcal{F}(U)$ with $s|_{U_i}=s_i$.

**Definition.** A morphism of sheaves $\varphi:\mathcal{F}\to\mathcal{G}$ is a morphism of presheaves. Its kernel is the sheaf $U\mapsto\ker(\varphi_U)$ and its cokernel is the sheafification of $U\mapsto\operatorname{coker}(\varphi_U)$. A sequence of sheaves of abelian groups is exact when it is exact on every stalk; equivalently kernels and images agree as sheaves rather than merely sectionwise.

The sheaf of regular functions $\mathcal{O}_X$ on a variety sends an open $U$ to regular functions $U\to k$ and has restriction maps by restriction of functions. On a discrete space the sheaf condition reduces to independent choices over points.

## Theorem and proof

**Theorem.** Let $\mathcal{F}$ be a sheaf on a topological space $X$. Then:
1. $\mathcal{F}(\emptyset)$ is a singleton (or the zero object in an additive category).
2. Sections of $\mathcal{F}$ over a disjoint union of open sets decompose as a product: $\mathcal{F}(U\sqcup V)\cong\mathcal{F}(U)\times\mathcal{F}(V)$.
3. If $U=\bigcup_i U_i$ and each section $s_i$ is specified compatibly, the glued section $s$ is unique.
4. A morphism of sheaves of abelian groups is an isomorphism if and only if it induces an isomorphism on every stalk.

**Proof sketch.** Apply locality to the empty cover of the empty open set to see that any two sections of $\mathcal{F}(\emptyset)$ agree, giving uniqueness; gluing over the empty family supplies existence of the unique empty section. For disjoint $U,V$, incompatibility on $U\cap V=\emptyset$ is vacuous, so gluing gives a map $\mathcal{F}(U)\times\mathcal{F}(V)\to\mathcal{F}(U\sqcup V)$ whose inverse is restriction, yielding the product decomposition. Uniqueness of glued sections is locality. For stalkwise isomorphisms, injectivity and surjectivity of a sheaf morphism are local properties on opens, and a sectionwise local inverse glues by the sheaf axiom because the inverse is locally unique. This derivation shows that sheaves are local objects and that stalks detect equality of morphisms.

On a finite discrete space with $n$ points and stalks of size $k$, the product formula iterated gives $k^n$ global sections, matching independent choices at the points.

## Worked example and failure modes

**Worked example.** Let $X=\{p,q\}$ be a discrete space with two points and let $\mathcal{F}$ be a sheaf of sets with $\mathcal{F}(\{p\})=A$, $\mathcal{F}(\{q\})=B$ and stalks of sizes $k_1,k_2$. Then the sheaf condition forces $\mathcal{F}(X)\cong A\times B$. If $k_1=3$ and $k_2=4$, then $|\mathcal{F}(X)|=3\cdot4=12$. Every pair of local sections on $\{p\}$ and $\{q\}$ glues uniquely because the intersection is empty, and there are 12 such pairs.

**Counterexample.** The presheaf of bounded continuous real-valued functions on $\mathbb{R}$ with ordinary restriction is not a sheaf. Cover $\mathbb{R}$ by the open intervals $U_n=(n-1,n+1)$ for $n\in\mathbb{Z}$ and let $f_n(x)=x$ on each $U_n$. Each $f_n$ is bounded on the bounded interval $U_n$ because $|x|\le |n|+1$ there. The restrictions agree on every overlap $U_m\cap U_n$ because both equal the function $x$. A glued global section would have to be a bounded continuous function on $\mathbb{R}$ restricting to $x$ on each $U_n$, hence equal to $x$ everywhere, which is unbounded. Thus compatible local bounded sections do not glue to a bounded global section.

**Common mistake.** A student may treat sheaf surjectivity as sectionwise surjectivity. A morphism of sheaves $\varphi:\mathcal{F}\to\mathcal{G}$ is surjective when every stalk is surjective, which means every local section of $\mathcal{G}$ lifts only after shrinking its domain, not necessarily on the original open set. The exact sequence is measured by cohomology, and $H^1$ can obstruct lifting a global section to a global section of $\mathcal{F}$.

## Related concepts

This lesson builds on presheaves. It leads to stalks, sheafification, ringed spaces, schemes and sheaf cohomology, where local-to-global obstructions are measured.
