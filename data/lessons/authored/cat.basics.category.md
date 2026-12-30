# Categories and composition

A category packages mathematical objects together with structure-preserving morphisms, a rule for composing compatible morphisms and an identity morphism at every object. The axioms are deliberately minimal: composition is associative and identities act trivially. This lesson unpacks the axioms, counts morphisms in finite categories and explains why the category of sets is the basic model for concrete examples.

## Definition and notation

A **category** $\mathcal{C}$ consists of a class of objects, a collection $\operatorname{Hom}_{\mathcal{C}}(x,y)$ of morphisms for each ordered pair of objects, a composition map $\operatorname{Hom}(y,z)\times\operatorname{Hom}(x,y)\to\operatorname{Hom}(x,z)$, written $(g,f)\mapsto g\circ f$ and an identity $1_x\in\operatorname{Hom}(x,x)$ for every object $x$. Composition is associative: $(h\circ g)\circ f=h\circ(g\circ f)$ whenever the composites are defined. Identities satisfy $f\circ 1_x=f$ and $1_y\circ f=f$ for every $f\in\operatorname{Hom}(x,y)$. The hom-sets are pairwise disjoint, so every morphism has a unique domain and codomain.

## Objects, hom-sets and total morphism counts

Because hom-sets partition the morphisms, the total number of morphisms in a finite category is the sum of the cardinalities of all its hom-sets. If a finite category has $n$ objects, $k$ endomorphisms at each object including the identity and $m$ morphisms from $x$ to $y$ for each ordered pair of distinct objects, then the total is $nk+n(n-1)m$. The factor $n(n-1)$ counts ordered pairs of distinct objects because a morphism from $x$ to $y$ is different from a morphism from $y$ to $x$.

## Composition and associativity

Composition is defined only for composable pairs: $f\in\operatorname{Hom}(a,b)$ followed by $g\in\operatorname{Hom}(b,c)$ produces $g\circ f\in\operatorname{Hom}(a,c)$. Associativity lets us write $h\circ g\circ f$ without parentheses. In a finite category where each hom-set between distinct objects has $k$ morphisms, a composable pair with three distinct objects is chosen by selecting the ordered triple $(a,b,c)$ in $n(n-1)(n-2)$ ways and then selecting $f$ and $g$ in $k$ ways each, giving $n(n-1)(n-2)k^2$ pairs.

## Finite models in the category of sets

The category $\mathbf{Set}$ has sets as objects and functions as morphisms, with ordinary composition and identity functions. For finite sets, a morphism from an $n$-element set to an $m$-element set is a function, so there are $m^n$ morphisms: each of the $n$ inputs chooses one of the $m$ outputs independently. This finite count is the model against which structural definitions in the domain are tested.

## Theorem and proof sketch

**Theorem.** In any category, identities are unique and an isomorphism has a unique inverse.

- Proof. Suppose $e$ and $e'$ are both identities at an object $x$. Then $e=e\circ e'=e'$ by the left identity law for $e'$ and the right identity law for $e$. If $f:x\to y$ has inverses $g$ and $g'$, then $g=g\circ 1_y=g\circ(f\circ g')=(g\circ f)\circ g'=1_x\circ g'=g'$ by associativity and the two-sided inverse equations. Hence inverses are unique when they exist.

## Worked example

A finite category has 4 objects. Each object has 2 endomorphisms including its identity and each ordered pair of distinct objects has 3 morphisms. The endomorphisms number $4\cdot 2=8$. The distinct ordered pairs number $4\cdot 3=12$ and they contribute $12\cdot 3=36$ morphisms. The category therefore has $8+36=44$ morphisms in total.

## Counterexample and common mistake

A directed graph with objects 1,2 and one arrow $f:1\to 2$ is not a category. There is no identity $1_1$ at object 1, so the identity axiom fails. Adding $1_1,1_2$ but still omitting a composite for any composable pair also fails the closure requirement, because a category requires every composite to exist.

### Common mistake

A common mistake is to count only nonidentity morphisms or to forget that the $n$ identities belong to the $n$ endomorphism sets. In the counted formula above, $k$ already includes the identity at each object. Double-counting identities or omitting them changes the total by $n$.

## Related concepts

This lesson builds on module homomorphisms and chain complexes. It provides the foundation for monomorphisms and epimorphisms, opposite categories, functors and universal properties.
