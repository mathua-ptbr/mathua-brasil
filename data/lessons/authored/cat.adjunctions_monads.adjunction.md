# Adjoint functors

An adjunction consists of functors $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{C}$ together with a natural bijection between hom-sets or equivalently unit and counit transformations. Adjoints are ubiquitous in algebra and topology, turning free constructions into left adjoints and forgetful functors into right adjoints. This lesson defines adjunctions, works with the product-exponential adjunction in sets and counts adjunctions between discrete categories.

## Definition and notation

Functors $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{C}$ form an **adjunction** $F\dashv G$ when there is a natural bijection $$\operatorname{Hom}_{\mathcal{D}}(F(x),y)\cong\operatorname{Hom}_{\mathcal{C}}(x,G(y))$$ for all objects $x,y$. The functor $F$ is the **left adjoint** and $G$ is the **right adjoint**. The bijection is natural in $x$ and $y$ with respect to morphisms in the two categories.

## Definition and hom-set characterization of adjunctions

Adjunction can be stated by a bijection of hom-sets natural in both arguments. In the category of finite sets, if $F(A)$ has $n$ elements and $Y$ has $m$ elements, then $\operatorname{Hom}(F(A),Y)$ has $m^n$ elements: a function from an $n$-element set to an $m$-element set. The adjunction bijection says the same set has the cardinality of $\operatorname{Hom}(A,G(Y))$, which constrains $G(Y)$ to have size compatible with this formula.

## Product-exponential adjunction in sets

The functor $F(X)=A\times X$ is left adjoint to the functor $G(Y)=Y^A$ of functions from $A$ to $Y$. The bijection sends a function $f:A\times X\to Y$ to the curried function $\widetilde{f}:X\to Y^A$ given by $\widetilde{f}(x)(a)=f(a,x)$. If $A$ has $a$ elements, $X$ has $x$ elements and $Y$ has $y$ elements, then $Y^A$ has $y^a$ elements and the number of morphisms $X\to Y^A$ is $(y^a)^x=y^{ax}$.

## Adjunctions between discrete categories

Let $D_n$ and $D_m$ be discrete categories on $n$ and $m$ objects. A functor $F:D_n\to D_m$ has a right adjoint exactly when $F$ is a bijection on objects. Indeed in a discrete category each hom-set is either empty or a singleton, so the adjunction bijections force $F(x)=y$ if and only if $x=G(y)$, making $G$ inverse to $F$. Thus adjoint functors exist only when $n=m$ and there are $n!$ functors with a right adjoint.

## Theorem and proof sketch

**Theorem.** A functor $F:\mathcal{C}\to\mathcal{D}$ has a right adjoint if and only if for every $y\in\mathcal{D}$ the functor $\operatorname{Hom}_{\mathcal{D}}(F(-),y)$ is representable and then the representing objects can be chosen to define $G$.

- Proof. Note that $\operatorname{Hom}_{\mathcal{D}}(F(-),y)$ is a contravariant functor on $\mathcal{C}$. If $F\dashv G$, then by the adjunction bijection it is naturally isomorphic to $\operatorname{Hom}_{\mathcal{C}}(-,G(y))$, which is representable by $G(y)$. Conversely, if each $\operatorname{Hom}(F(-),y)$ is represented by some object $G(y)$, the choices are unique up to isomorphism by Yoneda and assemble into a functor $G$ on morphisms using naturality; the representing isomorphisms then give the adjunction bijections natural in both variables.

## Worked example

In $\mathbf{Set}$ let $A$ have 2 elements, $X$ have 3 elements and $Y$ have 4 elements. The set $Y^A$ has $4^2=16$ functions from $A$ to $Y$ and the number of morphisms $X\to Y^A$ is $16^3=4096=4^{2\cdot3}$. On the other side, $A\times X$ has $2\cdot3=6$ elements and there are $4^6=4096$ functions $A\times X\to Y$, matching the adjunction. Between discrete categories on 3 objects, there are $3!=6$ functors with a right adjoint.

## Counterexample and common mistake

The inclusion of a non-full subcategory does not automatically have a right or left adjoint. For example the forgetful functor from the category of fields and ring homomorphisms to the category of rings does not have a left adjoint: there is no free field on the zero ring or on a ring with zero divisors that can receive a unique ring homomorphism from that ring into every field. Existence of adjoints is a strong condition, not a formal consequence of being a forgetful functor.

### Common mistake

A common mistake is to write the adjunction bijection with the functors reversed, $\operatorname{Hom}(G(y),x)\cong\operatorname{Hom}(y,F(x))$. The left adjoint appears on the left of the source hom-set and the right adjoint on the right of the target hom-set in the standard formula $\operatorname{Hom}(F(x),y)\cong\operatorname{Hom}(x,G(y))$. Reversing the roles changes which functor is left adjoint and usually yields a false statement.

## Related concepts

This lesson builds on functors and universal elements. It leads to unit and counit, the hom-set definition, free-forgetful adjunctions, preservation of limits by right adjoints and Kan extensions.
