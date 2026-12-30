# Concrete categories

A concrete category is equipped with a faithful forgetful functor to the category of sets, so each object has an underlying set and each morphism has an underlying function. The forgetful functor remembers enough to distinguish morphisms but need not preserve injectivity or surjectivity in both directions. This lesson studies the forgetful functor, monomorphisms and isomorphisms in concrete categories.

## Definition and notation

A **concrete category** is a pair $(\mathcal{C},U)$ where $\mathcal{C}$ is a category and $U:\mathcal{C}\to\mathbf{Set}$ is a faithful functor. The set $U(x)$ is the **underlying set** of an object $x$ and $U(f)$ is the **underlying function** of a morphism $f$. Faithfulness means that if $U(f)=U(g)$ for morphisms with the same domain and codomain, then $f=g$.

## Concrete categories and the forgetful functor

The category of sets with its identity functor is the prototypical concrete category; the category of groups with its forgetful functor to sets is another. For finite sets, the underlying function of a morphism from an $n$-element set to an $m$-element set is simply a function, so there are $m^n$ morphisms. Faithfulness guarantees that two distinct morphisms cannot have the same underlying function, so counting underlying functions counts morphisms.

## Monomorphisms under a faithful forgetful functor

In a concrete category, a morphism whose underlying function is injective is always a monomorphism. If $U(f)$ is injective and $f\circ g=f\circ h$, then $U(f)\circ U(g)=U(f)\circ U(h)$, so injectivity of $U(f)$ gives $U(g)=U(h)$ and faithfulness of $U$ gives $g=h$. In the concrete category of finite sets every monomorphism has injective underlying function, so monomorphisms from an $a$-element set to a $b$-element set number the falling factorial $b(b-1)\cdots(b-a+1)$.

## Isomorphisms in concrete categories

An isomorphism in a concrete category has a bijective underlying function, but the converse can fail when the bijection does not respect the extra structure. In the concrete category of finite sets, structure is trivial, so isomorphisms are exactly bijections. An isomorphism from an $n$-element set to an $m$-element set exists exactly when $n=m$ and then there are $n!$ isomorphisms.

## Theorem and proof sketch

**Proposition.** Let $(\mathcal{C},U)$ be a concrete category. If $f:x\to y$ is a morphism whose underlying function $U(f)$ is injective, then $f$ is a monomorphism of $\mathcal{C}$.

- Proof. Let $g,h:z\to x$ satisfy $f\circ g=f\circ h$. Applying the functor $U$ gives $U(f)\circ U(g)=U(f)\circ U(h)$. Since $U(f)$ is an injective function, composing on the left by $U(f)$ cancels and yields $U(g)=U(h)$. Faithfulness of $U$ now implies $g=h$. Hence $f$ is left-cancellable, which is the definition of a monomorphism.

## Worked example

In the concrete category of finite sets, consider morphisms from a 3-element set to a 7-element set. The number of monomorphisms is $7\cdot 6\cdot 5=210$, since the first input has 7 possible images, the second has 6 and the third has 5. The number of isomorphisms from a 4-element set to another 4-element set is $4!=24$.

## Counterexample and common mistake

The forgetful functor from groups to sets is faithful, yet a group homomorphism with bijective underlying function is an isomorphism only because the inverse function automatically respects multiplication: if $\varphi(ab)=\varphi(a)\varphi(b)$ and $\varphi$ is bijective, then $\varphi^{-1}(xy)=\varphi^{-1}(x)\varphi^{-1}(y)$. For a category of topological spaces, however, a continuous bijection need not have continuous inverse, so not every bijective underlying map is an isomorphism.

### Common mistake

A common mistake is to assume that a faithful forgetful functor reflects every categorical property in the strongest possible sense. Faithfulness gives injectivity on each hom-set, so monomorphisms with injective underlying function are monomorphisms, but monomorphisms in the concrete category need not always have injective underlying function; stronger conditions such as the existence of a free object are needed for that reflection.

## Related concepts

This lesson builds on subcategories and the definition of a group. It leads to free-forgetful adjunctions, representable functors and the Yoneda embedding, which turns any category into a concrete category of presheaves.
