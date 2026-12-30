# Sheafification

Sheafification turns any presheaf into a sheaf without changing its stalks. It is the left adjoint of the inclusion of sheaves into presheaves, so it is the universal way to impose the gluing axiom. The construction via compatible germs is explicit and preserves finite limits, which makes sheafification compatible with kernels and makes constant presheaves into constant sheaves carrying locally constant sections.

## Definitions and hypotheses

Let $\mathcal{F}$ be a presheaf on a topological space $X$. Its sheafification is a sheaf $\mathcal{F}^\#$ together with a morphism of presheaves $\eta:\mathcal{F}\to\mathcal{F}^\#$ satisfying the universal property: for every sheaf $\mathcal{G}$, precomposition with $\eta$ gives a bijection
$$\operatorname{Hom}_{\mathrm{Sh}}(\mathcal{F}^\#,\mathcal{G})\cong\operatorname{Hom}_{\mathrm{PSh}}(\mathcal{F},\mathcal{G}).$$

**Definition.** The plus construction sets
$$\mathcal{F}^+(U)=\left\{\text{compatible families }(s_x)_{x\in U},\, s_x\in\mathcal{F}_x\text{ locally represented}\right\}/\sim,$$
where a family is locally represented when every point $x\in U$ has a neighborhood $V\subset U$ and a section $s\in\mathcal{F}(V)$ with $s_y=s_y$ at all $y\in V$. One defines $\mathcal{F}^\#=(\mathcal{F}^+)^+$, and for many presheaves one plus step already suffices. The map $\eta$ sends a section over $U$ to the family of its germs.

## Theorem and proof

**Theorem.** Let $\mathcal{F}$ be a presheaf on $X$. Then:
1. $\mathcal{F}^\#$ is a sheaf and the unit map $\eta:\mathcal{F}\to\mathcal{F}^\#$ induces a bijection on every stalk: $(\mathcal{F}^\#)_x\cong\mathcal{F}_x$.
2. Two presheaves with the same stalks have isomorphic sheafifications.
3. Sheafification is exact: it preserves finite limits and all colimits of presheaves of abelian groups, and the sheafification of a constant presheaf with value a set or group $A$ is the constant sheaf of locally constant functions with values in $A$.
4. $\mathcal{F}$ is already a sheaf if and only if $\eta:\mathcal{F}\to\mathcal{F}^\#$ is an isomorphism.

**Proof sketch.** Locality and gluing of $\mathcal{F}^\#$ follow by checking compatible local germ families on covers: a germ family determines its representative sections locally and covers glue because sections agreeing on overlaps glue in the plus construction. For the stalk, a germ of $\mathcal{F}^\#$ is represented by a section over a neighborhood, which is locally a compatible family of germs of $\mathcal{F}$; shrinking around the point extracts a single germ of $\mathcal{F}$, and the two directions are inverse. Exactness follows because filtered colimits computing stalks are exact and kernels of sheaves are computed sectionwise; colimits at the sheaf level are sheafified presheaf colimits. For the universal property, a presheaf map $\mathcal{F}\to\mathcal{G}$ with $\mathcal{G}$ a sheaf sends compatible germ families to compatible families of germs in $\mathcal{G}$ which glue uniquely. This derivation explains why sheafification is the identity on sheaves and invisible on stalks.

## Worked example and failure modes

**Worked example.** On the two-point discrete space $X=\{p,q\}$, take the constant presheaf $\mathcal{F}(U)=A$ for every nonempty open $U$ with identity restrictions. Its stalks are $\mathcal{F}_p=A$ and $\mathcal{F}_q=A$. The sheafification $\mathcal{F}^\#$ is the constant sheaf of locally constant functions on $X$ with values in $A$, which is the product sheaf $A\times A$. If $A$ is a set with $k$ elements, then $|\mathcal{F}^\#(X)|=k^2$. For instance with $k=3$ the sheafified global sections number 9, whereas the original presheaf had only 3 global sections.

**Counterexample.** Sheafification does not generally preserve the number of global sections; it only preserves stalks. The constant presheaf $A$ on the discrete two-point space has $k$ global sections, while its sheafification has $k^2$ global sections. Thus a presheaf and its sheafification can differ on opens even though their stalks and local data agree. Similarly the map $\mathcal{F}(U)\to\mathcal{F}^\#(U)$ need not be onto every sheafified section; a sheafified section may only be locally represented.

**Common mistake.** Students sometimes think sheafification deletes sections or changes stalks to enforce gluing. It never changes any stalk, and it injects presheaf sections in a way compatible with locality; it adds the glued families that were missing. Also sheafification is not the same as taking global sections: the sheafification of a constant presheaf on a connected space has global sections equal to the constant value, not all functions to it.

## Related concepts

This lesson builds on presheaves, sheaves and stalks. It prepares ringed spaces, coherent sheaves, kernels and cokernels of sheaves and sheaf cohomology.
