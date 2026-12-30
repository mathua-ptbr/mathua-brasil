# Subcategories and full subcategories

A subcategory selects some objects and some of their morphisms while keeping identities and composition closed. A full subcategory keeps every morphism between the chosen objects, so it is determined entirely by a choice of objects. This lesson gives the closure conditions, counts full subcategories of finite categories and records how morphisms are counted inside them.

## Definition and notation

A **subcategory** $\mathcal{D}$ of a category $\mathcal{C}$ consists of a collection of objects of $\mathcal{C}$ and, for each pair of chosen objects, a subset $\operatorname{Hom}_{\mathcal{D}}(x,y)\subseteq\operatorname{Hom}_{\mathcal{C}}(x,y)$ such that every identity $1_x$ of a chosen object belongs to $\operatorname{Hom}_{\mathcal{D}}(x,x)$ and the composite in $\mathcal{C}$ of two morphisms in $\mathcal{D}$ again belongs to $\mathcal{D}$. The subcategory is **full** when $\operatorname{Hom}_{\mathcal{D}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(x,y)$ for all chosen objects $x,y$.

## Subcategories and closure under composition

A subcategory must contain the identity of each of its objects and must be closed under composition whenever the composites exist in the ambient category. Merely taking a subset of the objects and a subset of the arrows is not enough. For a discrete category, whose only morphisms are identities, every subcategory determined by a subset of objects is automatically full and closed, so there are $2^n$ full subcategories on $n$ objects.

## Full subcategories on subsets of objects

A full subcategory is determined by its object set: once the objects are chosen, all ambient morphisms between them must be retained. In a discrete category with $n$ objects, full subcategories with exactly $r$ objects are in bijection with $r$-element subsets of the $n$ objects and number $\binom{n}{r}$. The total number over all $r$ is $2^n$ by the binomial theorem.

## Counting morphisms in full subcategories

If a finite category has $n$ objects, $k$ endomorphisms at each object and $m$ morphisms between each ordered pair of distinct objects, then a full subcategory on $r$ chosen objects keeps all morphisms among them. The $r$ objects contribute $r$ endomorphism sets of size $k$, giving $rk$ morphisms and the $r(r-1)$ ordered pairs of distinct chosen objects contribute $r(r-1)m$ morphisms. The full subcategory therefore has $rk+r(r-1)m$ morphisms.

## Theorem and proof sketch

**Proposition.** A full subcategory of a category is determined uniquely by its set of objects and a full subcategory of a discrete category is simply the discrete category on the chosen subset.

- Proof. Let $\mathcal{D}$ be a full subcategory of $\mathcal{C}$ and let $\operatorname{Ob}(\mathcal{D})=S$. For any $x,y\in S$ fullness forces $\operatorname{Hom}_{\mathcal{D}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(x,y)$, so all morphism sets are fixed by $S$. Identities and composites already lie in these sets because $\mathcal{C}$ is a category. When $\mathcal{C}$ is discrete, every hom-set between distinct objects is empty and every endomorphism set is a singleton, so the only morphisms on $S$ are the identities and the full subcategory is the discrete category on $S$.

## Worked example

A discrete category has 5 objects. The number of full subcategories with exactly 2 objects is $\binom{5}{2}=10$ and the total number of full subcategories is $2^5=32$. Now let a finite category have 4 objects, 3 endomorphisms at each object and 2 morphisms between each ordered pair of distinct objects. A full subcategory on 2 objects has $2\cdot 3+2\cdot 1\cdot 2=10$ morphisms.

## Counterexample and common mistake

Consider the category $\mathbf{Set}$ and keep only the objects with at most one element, but keep only the identity maps and omit the unique map from the empty set to the singleton. This is not a subcategory, because the composite of the unique map from the empty set to the empty set with anything or the inclusion of the empty set into the singleton, requires the omitted map. Closure under composition and identities is part of the definition.

### Common mistake

A common misconception is that any choice of objects and any choice of morphisms among them forms a subcategory. For instance, in a category with two objects and a single nonidentity arrow $f$ that is not an identity, selecting only $f$ and omitting its domain identity violates the identity axiom. A subcategory must contain identities and all composites of its selected morphisms.

## Related concepts

This lesson builds on categories and composition. It leads to concrete categories, full embeddings, skeletons of categories and the Yoneda embedding into a presheaf category.
