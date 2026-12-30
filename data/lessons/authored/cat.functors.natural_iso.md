# Natural isomorphisms

A natural isomorphism is a natural transformation whose every component is an isomorphism. It identifies two functors as the same up to coherent relabeling and is the notion of equality used in category theory. This lesson characterizes natural isomorphisms, counts them on discrete categories and thin categories and shows how Yoneda computes natural isomorphisms between representable functors.

## Definition and notation

A natural transformation $\alpha:F\Rightarrow G$ is a **natural isomorphism** if there exists a natural transformation $\beta:G\Rightarrow F$ with $\beta\circ\alpha=1_F$ and $\alpha\circ\beta=1_G$. Equivalently, each component $\alpha_x:F(x)\to G(x)$ is an isomorphism in the target category; the inverses then automatically satisfy naturality.

## Natural isomorphisms have invertible components

A natural transformation is natural isomorphic exactly when each component is an isomorphism. To see this, if $\alpha$ has a natural inverse $\beta$, then $\beta_x\circ\alpha_x=1_{F(x)}$ and $\alpha_x\circ\beta_x=1_{G(x)}$, so every $\alpha_x$ is invertible. Conversely, if every $\alpha_x$ is invertible, define $\beta_x=\alpha_x^{-1}$; the naturality square for $\alpha$ rearranges to the naturality square for $\beta$. On a discrete category with $n$ objects where both functors assign an $a$-element set to each object, a natural isomorphism is an independent family of $n$ bijections, giving $(a!)^n$ natural isomorphisms.

## Natural isomorphisms into thin categories

In a thin category the only isomorphisms are identities, because an inverse pair $f:x\to y$ and $g:y\to x$ forces $x=y$ in an antisymmetric poset. Hence for functors $F,G$ from a discrete category on $n$ objects to a chain with $m$ elements, an isomorphism $\alpha_x:F(x)\to G(x)$ forces $F(x)=G(x)$ at every object. A pair $(F,G)$ is naturally isomorphic exactly when $F=G$ and each such pair gives a unique natural isomorphism. There are $m^n$ such pairs.

## Natural isomorphisms of representable functors

By the Yoneda lemma, natural transformations $\operatorname{Hom}(A,-)\Rightarrow\operatorname{Hom}(B,-)$ between covariant representable functors on sets correspond to functions $B\to A$. Such a transformation is a natural isomorphism exactly when the corresponding function is a bijection. Hence in $\mathbf{Set}$ natural isomorphisms from $\operatorname{Hom}(A,-)$ to $\operatorname{Hom}(B,-)$ exist only when $|A|=|B|$ and there are $n!$ of them when both sets have size $n$.

## Theorem and proof sketch

**Theorem.** A natural transformation is a natural isomorphism if and only if all of its components are isomorphisms.

- Proof. Let $\alpha:F\Rightarrow G$ be a natural transformation. If $\alpha$ has a natural inverse $\beta$, evaluating the inverse equations at each object $x$ gives $\beta_x\circ\alpha_x=1_{F(x)}$ and $\alpha_x\circ\beta_x=1_{G(x)}$, so each component is an isomorphism. Conversely suppose each $\alpha_x$ has an inverse $\beta_x$. For a morphism $f:x\to y$, start from $G(f)\circ\alpha_x=\alpha_y\circ F(f)$. Compose on the left with $\beta_y$ and on the right with $\beta_x$ to obtain $\beta_y\circ G(f)=\beta_y\circ\alpha_y\circ F(f)\circ\beta_x=F(f)\circ\beta_x$, which is the naturality square for $\beta$. The componentwise inverses therefore assemble into a natural transformation inverse to $\alpha$.

## Worked example

On the discrete category with 2 objects, two functors assigning a 3-element set to each object have $(3!)^2=6^2=36$ natural isomorphisms. Two functors from a discrete category on 3 objects to a chain with 4 elements are naturally isomorphic only when they agree everywhere, so there are $4^3=64$ naturally isomorphic ordered pairs. On finite sets, the number of natural isomorphisms from $\operatorname{Hom}(A,-)$ to $\operatorname{Hom}(B,-)$ is $4!=24$ when $|A|=|B|=4$ and is 0 when the sizes differ.

## Counterexample and common mistake

A natural transformation whose components are merely injective or merely surjective need not be a natural isomorphism. For example, in the category of finite-dimensional vector spaces, the natural transformation from the identity functor to the double-dual functor is a natural isomorphism, while the natural map from a vector space to its dual requires a choice of basis and is not natural.

### Common mistake

A common error is to think that two isomorphic functors must have the same value on every object. A natural isomorphism allows a coherent family of isomorphisms between the values, not equality. For example, on finite sets let $F(X)=X\times\{0\}$ and let $G(X)=X$. The components $F(X)\to G(X)$ given by $(x,0)\mapsto x$ are natural isomorphisms because every function $f:X\to Y$ satisfies $f(x)=f(x)$. The functors have different values as sets at each object yet are naturally isomorphic.

A second misconception is to replace naturality by componentwise invertibility alone. Naturality is what makes inverted components glue into a natural isomorphism. A family of bijections that fails to commute with the action of morphisms does not define a natural transformation, even though each individual component is invertible.

## Related concepts

This lesson builds on natural transformations. It leads to functor categories, equivalence of categories, the Yoneda lemma and the notion of representable functors being unique up to natural isomorphism.
