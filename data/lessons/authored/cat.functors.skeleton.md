# Skeletons of categories

A skeleton of a category picks one object from each isomorphism class and keeps all morphisms between the chosen objects. It is a small strict model of the category up to equivalence and every category is equivalent to any of its skeletons. This lesson defines skeletons, computes their objects and morphisms for discrete categories, groupoids and thin categories and proves uniqueness up to isomorphism.

## Definition and notation

A **skeleton** of a category $\mathcal{C}$ is a full subcategory $\mathcal{S}$ containing exactly one object from each isomorphism class of $\mathcal{C}$. Equivalently, every object of $\mathcal{C}$ is isomorphic to an object of $\mathcal{S}$ and no two distinct objects of $\mathcal{S}$ are isomorphic. The two formulations are equivalent up to replacing objects by isomorphic copies.

## Skeletons and isomorphism classes

A skeleton has exactly one object for each isomorphism class of the original category. If a finite category has $n$ objects partitioned into isomorphism classes of size $k$ each, then there are $n/k$ isomorphism classes and the skeleton has $n/k$ objects. In particular, a skeleton of a discrete category on $n$ objects has $n$ objects. More generally, the inclusion of a skeleton into the original category is an equivalence of categories.

## Skeletons of groupoids

In a groupoid every morphism is an isomorphism, so isomorphism classes of objects are the connected components. A skeleton of a groupoid with $c$ connected components and $k$ automorphisms at each object has $c$ objects, one per component and each object has $k$ automorphisms. There are no morphisms between distinct skeleton objects because objects in different components are not isomorphic. Hence the skeleton has $ck$ morphisms in total.

## Skeletons of thin categories

A thin category coming from a partial order has no distinct isomorphic objects: if $x\le y$ and $y\le x$ then antisymmetry gives $x=y$. Therefore every poset category equals its own skeleton. For a product of chains of $a$ and $b$ elements, comparability is coordinatewise and the number of morphisms in this skeleton is $\frac{a(a+1)}{2}\cdot\frac{b(b+1)}{2}$.

## Theorem and proof sketch

**Proposition.** Every category is equivalent to any skeleton and any two skeletons of the same category are isomorphic.

- Proof. Let $\mathcal{S}$ be a skeleton of $\mathcal{C}$ with inclusion functor $i:\mathcal{S}\to\mathcal{C}$. By construction every object of $\mathcal{C}$ is isomorphic to an object of $\mathcal{S}$, so $i$ is essentially surjective. Because $\mathcal{S}$ is a full subcategory, $i$ is fully faithful: each hom-set of $\mathcal{S}$ is exactly the corresponding hom-set of $\mathcal{C}$. Hence $i$ is an equivalence. If $\mathcal{S}'$ is another skeleton, choosing for each $s\in\mathcal{S}$ the unique $s'\in\mathcal{S}'$ isomorphic to it and choosing an isomorphism gives a functor inverse to the comparison in both directions up to natural isomorphism and fullness makes the skeleton-level functor an isomorphism of categories.

## Worked example

A finite category has 12 objects in isomorphism classes of size 3 each, so it has $12/3=4$ classes and a skeleton with 4 objects. A groupoid with 3 connected components and 4 automorphisms at each object has a skeleton with 3 objects and $3\cdot4=12$ morphisms. The thin category of the product of a 3-element chain and a 4-element chain has $6\cdot10=60$ morphisms and is its own skeleton.

## Counterexample and common mistake

A category can contain two distinct isomorphic objects, so it need not equal its skeleton. The category with two objects $x,y$ and an isomorphism between them has a skeleton with one object and automorphism group isomorphic to the original automorphism group. Saying a category equals its skeleton would wrongly collapse these isomorphic objects in the original category.

### Common mistake

A common mistake is to treat a skeleton as canonically given. Any two skeletons of the same category are isomorphic, but the isomorphism is not canonical because it depends on choices of isomorphisms between representatives. The equivalence between a category and its skeleton is canonical only up to natural isomorphism, not as a strict functor.

## Related concepts

This lesson builds on equivalence of categories. It leads to classifying spaces of groupoids, the theory of cardinals as skeletons of sets and the Yoneda embedding into presheaf categories.
