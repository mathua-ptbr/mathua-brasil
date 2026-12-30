# Presheaves on topological spaces

A presheaf is a contravariant functor from the open sets of a topological space to sets, abelian groups or rings. It assigns local data to each open set and restriction maps that turn data on a larger open set into data on a smaller one. Every sheaf is a presheaf satisfying a gluing axiom, but a presheaf can fail to glue sharply, so examples of presheaves that are not sheaves clarify exactly what the sheaf condition adds.

## Definitions and hypotheses

Let $X$ be a topological space and let $\mathcal{C}$ be a category such as sets, abelian groups or rings. With the category of opens $\operatorname{Open}(X)$ where morphisms are inclusions, a presheaf $\mathcal{F}$ on $X$ with values in $\mathcal{C}$ is a contravariant functor
$$\mathcal{F}:\operatorname{Open}(X)^{\mathrm{op}}\to\mathcal{C}.$$
Thus for every open $U\subset X$ one has an object $\mathcal{F}(U)$ of sections, and for $V\subset U$ a restriction map
$$\operatorname{res}_{U,V}:\mathcal{F}(U)\to\mathcal{F}(V)$$
satisfying $\operatorname{res}_{U,U}=\operatorname{id}$ and $\operatorname{res}_{U,W}=\operatorname{res}_{V,W}\circ\operatorname{res}_{U,V}$ whenever $W\subset V\subset U$.

**Definition.** A morphism of presheaves $\varphi:\mathcal{F}\to\mathcal{G}$ is a natural transformation: a family of maps $\varphi_U:\mathcal{F}(U)\to\mathcal{G}(U)$ commuting with all restriction maps. If $\mathcal{F}$ is a presheaf of rings then each $\mathcal{F}(U)$ is a ring and each restriction map is a ring homomorphism. The presheaf is called separated if two sections agreeing on a cover are equal, and a sheaf if in addition compatible sections glue uniquely.

## Theorem and proof

**Theorem.** Let $X$ be a topological space and let $\{U_i\}_{i\in I}$ be an open cover of an open set $U\subset X$. A presheaf $\mathcal{F}$ of sets is a sheaf if and only if for every such cover the map
$$\mathcal{F}(U)\longrightarrow \prod_{i\in I}\mathcal{F}(U_i)\underset{\prod_{i,j}\mathcal{F}(U_i\cap U_j)}{\rightrightarrows}$$
sending $s\mapsto(s|_{U_i})$ is an equalizer: two families $(s_i)$ agree on all overlaps $U_i\cap U_j$ precisely when they come from a unique $s\in\mathcal{F}(U)$.

**Proof sketch.** The equalizer condition is exactly the pair of sheaf axioms. Injectivity of the displayed map is locality: if $s,t\in\mathcal{F}(U)$ have the same restriction to every $U_i$, then $s=t$. The image condition is gluing: a compatible family $(s_i)$ has at most one global section, and existence of a global section is exactly the requirement that every compatible family arise from some $s\in\mathcal{F}(U)$. The compatibility on pairwise overlaps is sufficient because equality of restrictions is a point-local assertion once the cover glues; in a category without products one phrases the same condition via fibre products. This derivation explains why sheaves are presheaves whose sections on a union are determined locally and completely.

Every sheaf is a presheaf by forgetting the gluing axiom. The converse fails for constant presheaves on disconnected spaces and for bounded functions under ordinary restriction.

## Worked example and failure modes

**Worked example.** Let $X=\{p,q\}$ be a two-point discrete space with opens $\emptyset,\{p\},\{q\},\{p,q\}$. Define a presheaf of rings $\mathcal{F}$ by
$$\mathcal{F}(\emptyset)=0,\qquad \mathcal{F}(\{p\})=\mathcal{F}(\{q\})=k,\qquad \mathcal{F}(X)=k\times k,$$
with restriction maps projections to the two coordinates and zero maps to empty. The functorial identities are immediate from associativity of projections. For the cover $X=\{p\}\cup\{q\}$ the sheaf condition holds because a compatible pair is just an arbitrary pair in $k\times k$, matching $\mathcal{F}(X)$. Thus $\mathcal{F}$ is actually a sheaf on the discrete space.

**Counterexample.** The constant presheaf with $\mathcal{F}(U)=k$ for every nonempty open $U$ and all restriction maps the identity is a presheaf but not a sheaf on the two-point discrete space. The sections $1\in\mathcal{F}(\{p\})$ and $0\in\mathcal{F}(\{q\})$ are compatible because their restrictions to $\{p\}\cap\{q\}=\emptyset$ are equal. Yet $\mathcal{F}(X)=k$ has no element that restricts to both 1 at $p$ and 0 at $q$, so gluing fails.

**Common mistake.** Students often say that a presheaf is just a sheaf without mentioning gluing, or that any family of local sections glues. The constant presheaf example shows that compatibility on overlaps is necessary and that the value on a union must be large enough to contain all pairs of local sections. In general the sheafification is needed before gluing works globally.

## Related concepts

This lesson builds on contravariant functors and open sets. It leads to sheaves, stalks, sheafification, ringed spaces and schemes built from sheaves of rings.
