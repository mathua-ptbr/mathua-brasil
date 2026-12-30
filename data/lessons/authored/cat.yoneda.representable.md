# Representable functors

A functor is representable when it is naturally isomorphic to a hom functor. The representing object encodes the functor completely and the Yoneda lemma says that natural transformations out of a representable functor are just elements of the target functor at the representing object. This lesson defines representable functors, counts their total cardinalities and natural isomorphisms between them and proves uniqueness of representing objects.

## Definition and notation

A covariant functor $F:\mathcal{C}\to\mathbf{Set}$ is **representable** if there is an object $c$ of $\mathcal{C}$ and a natural isomorphism $\operatorname{Hom}(c,-)\cong F$. The object $c$ is a **representing object** of $F$. Contravariantly, $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ is representable if $F\cong\operatorname{Hom}(-,c)$ for some $c$.

## Representable functors and representing objects

A representable functor inherits the cardinality pattern of a hom functor. In a finite category with $n$ objects, $k$ endomorphisms at each object and $m$ morphisms from the representing object to each other object, the representable functor has $k+(n-1)m$ elements across all objects, exactly as the corresponding hom functor does. Representability is a structural condition: the functor is determined by the hom-sets out of one object.

## Yoneda counts natural transformations

The Yoneda lemma gives a bijection between natural transformations $\operatorname{Hom}(A,-)\Rightarrow F$ and elements of $F(A)$. If $F(X)=X^k$ is the $k$-fold Cartesian product functor on finite sets and $A$ has $n$ elements, then $F(A)$ has $n^k$ elements, so there are $n^k$ natural transformations from $\operatorname{Hom}(A,-)$ to $F$. Notice that the count does not require $F$ to be representable; Yoneda computes transformations out of a representable functor into any functor.

## Uniqueness of representing objects

If $F$ is represented by both $A$ and $B$, then $\operatorname{Hom}(A,-)$ and $\operatorname{Hom}(B,-)$ are naturally isomorphic. By Yoneda natural isomorphisms between these functors correspond to bijections $B\to A$, so a representing object is unique up to isomorphism. In finite sets an $n$-element set and an $m$-element set represent the same functor only when $n=m$ and then there are $n!$ natural isomorphisms between the two representables.

## Theorem and proof sketch

**Theorem.** If an object $c$ represents a functor $F:\mathcal{C}\to\mathbf{Set}$, then for every object $x$ evaluation at the identity $1_c$ gives a bijection $\operatorname{Nat}(\operatorname{Hom}(c,-),F)\to F(c)$ and hence $c$ is unique up to isomorphism among representing objects.

- Proof. This is the Yoneda lemma in the representable case. Given a natural transformation $\alpha:\operatorname{Hom}(c,-)\Rightarrow F$, send it to $\alpha_c(1_c)\in F(c)$. Given an element $u\in F(c)$, define $\alpha_x(f)=F(f)(u)$ for $f:c\to x$. Naturality of the resulting family follows from functoriality of $F$ and the two constructions are inverse because $\alpha_x(f)=\alpha_x(f\circ1_c)=F(f)(\alpha_c(1_c))$ by naturality. If $A$ and $B$ both represent $F$, then $\operatorname{Hom}(A,-)\cong F\cong\operatorname{Hom}(B,-)$ and Yoneda identifies this natural isomorphism with a bijection $B\to A$, so $A$ and $B$ are isomorphic.

## Worked example

In finite sets, let $F(X)=X^3$ be the triple Cartesian product functor and let $A$ be a 4-element set. There are $4^3=64$ natural transformations from $\operatorname{Hom}(A,-)$ to $F$. If a finite category has 5 objects, 3 endomorphisms at each object and 2 morphisms from its representing object to each other object, the represented functor has $3+4\cdot2=11$ elements across all objects. Natural isomorphisms between $\operatorname{Hom}(A,-)$ and $\operatorname{Hom}(B,-)$ number $3!=6$ when both sets have size 3 and 0 otherwise.

## Counterexample and common mistake

The constant functor with value the empty set on $\mathbf{Set}$ is not representable: a representing object $A$ would require $\operatorname{Hom}(A,X)$ to be empty for every $X$, including $X=A$, where $\operatorname{Hom}(A,A)$ contains $1_A$. More generally representable functors preserve limits, which rules out many functors. For example the functor $X\mapsto X\sqcup X$ on finite sets fails to preserve the terminal object, since $\{*\}\sqcup\{*\}$ has two elements while the terminal object has one, so it is not representable.

### Common mistake

A common error is to think that every set-valued functor is representable. Representability is a strong condition tied to universal elements and preservation of limits. For example the power-set functor on finite sets has $2^n$ elements at an $n$-element set, while a representable functor on finite sets has $n^k$ elements at an $n$-element set for a fixed $k$ and $2^n$ is not of that form for $n\ge1$.

## Related concepts

This lesson builds on hom functors and natural isomorphisms. It leads to universal elements, the Yoneda lemma, the Yoneda embedding and uniqueness of objects defined by universal properties.
