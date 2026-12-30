# Slice and coslice categories

A slice category collects all morphisms into a fixed object, while a coslice category collects all morphisms out of it. Both constructions are ordinary categories whose morphisms are commuting triangles. They encode generalized elements, pointed objects and overcategories and their finite counts are easy to compute in thin categories and in categories with uniform hom-sets.

## Definition and notation

Let $\mathcal{C}$ be a category and $c$ an object. The **slice category** $\mathcal{C}/c$ has as objects the morphisms $f:x\to c$ of $\mathcal{C}$. A morphism in $\mathcal{C}/c$ from $f:x\to c$ to $g:y\to c$ is a morphism $h:x\to y$ in $\mathcal{C}$ with $g\circ h=f$. The **coslice category** $c/\mathcal{C}$ has objects the morphisms $c\to x$; a morphism from $c\to x$ to $c\to y$ is a morphism $h:x\to y$ with $h\circ f=g$.

## Objects of a slice category

Objects of $\mathcal{C}/c$ are the morphisms with codomain $c$. If a finite category has $n$ objects, $k$ endomorphisms at each object and $m$ morphisms from each other object into a fixed object $c$, then the objects of $\mathcal{C}/c$ are the $k$ endomorphisms of $c$ together with the $(n-1)m$ morphisms from the other objects into $c$. The total is $k+(n-1)m$. In a thin category of a chain with $n$ elements, the slice over the $j$-th object has exactly $j$ objects, corresponding to the chain elements at or below $j$.

## Coslice categories and reversed arrows

The coslice category $c/\mathcal{C}$ is the opposite of the slice category in the opposite category: $c/\mathcal{C}=(\mathcal{C}^{\mathrm{op}}/c)^{\mathrm{op}}$. Its objects are the morphisms out of $c$. In the thin category of a chain with $n$ elements, the coslice under the $i$-th object is the thin category of the upper interval from $i$ to $n$, which has $n-i+1$ objects.

## Slice morphisms in a finite category

In a slice category, morphisms are commuting triangles over $c$. If the ambient category is thin, a slice $\mathcal{C}/c$ is itself thin: its objects are the morphisms $x\to c$ and there is at most one morphism between two such objects. Over the $j$-th object of a chain with $n$ elements the slice is a chain with $j$ objects, hence it has $j(j+1)/2$ morphisms in total. Similarly the coslice under the $i$-th object is a chain with $n-i+1$ objects and $(n-i+1)(n-i+2)/2$ morphisms.

## Theorem and proof sketch

**Proposition.** The slice category $\mathcal{C}/c$ is a category and its identity at the object $f:x\to c$ is the identity $1_x$ of $x$ in $\mathcal{C}$.

- Proof. For $f:x\to c$, the commuting triangle condition for $1_x$ is $f\circ 1_x=f$, which holds by the identity law in $\mathcal{C}$. If $h:f\to g$ and $k:g\to l$ are slice morphisms with representatives $h:x\to y$ and $k:y\to z$, then $g\circ h=f$ and $l\circ k=g$. Associativity gives $l\circ(k\circ h)=(l\circ k)\circ h=g\circ h=f$, so $k\circ h$ is a slice morphism from $f$ to $l$. Associativity and identity laws are inherited from $\mathcal{C}$.

## Worked example

In the chain category with $n=6$ objects, the slice over the 4-th object is a chain with 4 objects and has $4\cdot5/2=10$ morphisms. The coslice under the 2-nd object has $6-2+1=5$ objects and has $5\cdot6/2=15$ morphisms. For a general finite category with 5 objects, 3 endomorphisms at each object and 2 morphisms from each other object into a fixed $c$, the slice over $c$ has $3+4\cdot2=11$ objects.

## Counterexample and common mistake

The slice category is not the full subcategory of $\mathcal{C}$ on the objects that map to $c$. For instance, in the category of sets, the slice $\mathbf{Set}/\{1,2\}$ has objects all functions into a two-element set; two different functions from the same domain are distinct objects even though they have the same domain object. Forgetful functors exist, but the slice remembers the structure map, not just the ambient object.

### Common mistake

Students sometimes forget the commuting condition and define slice morphisms to be arbitrary morphisms between the domains of the structure maps. If $f:x\to c$ and $g:y\to c$, an arbitrary $h:x\to y$ is not a morphism in $\mathcal{C}/c$ unless $g\circ h=f$. Omitting this triangle condition breaks composition and identity.

## Related concepts

This lesson builds on categories and composition. It leads to category of elements, presheaves, universal elements and the comma categories used to define adjunctions.
