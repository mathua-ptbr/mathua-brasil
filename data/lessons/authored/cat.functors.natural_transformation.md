# Natural transformations

A natural transformation compares two functors with the same source and target by assigning a component morphism at each object, subject to naturality squares for every morphism. It is the categorical notion of a structure-preserving family and the morphism in a functor category. This lesson defines natural transformations, counts them on discrete categories and constant functors and proves their vertical composition law.

## Definition and notation

Let $F,G:\mathcal{C}\to\mathcal{D}$ be functors. A **natural transformation** $\alpha:F\Rightarrow G$ assigns to each object $x$ of $\mathcal{C}$ a morphism $\alpha_x:F(x)\to G(x)$ in $\mathcal{D}$ such that for every morphism $f:x\to y$ in $\mathcal{C}$ the naturality square commutes: $G(f)\circ\alpha_x=\alpha_y\circ F(f)$. The morphisms $\alpha_x$ are the **components** of $\alpha$. If every $\alpha_x$ is an isomorphism, $\alpha$ is a natural isomorphism.

## Components and naturality squares

A natural transformation is data plus an equation. In the category of sets, if $F$ and $G$ are functors from a discrete category on $n$ objects, there are no nonidentity morphisms, so naturality imposes no condition and a natural transformation is simply an independent choice of function $F(i)\to G(i)$ at each object. If $F(i)$ has size $a$ and $G(i)$ has size $b$, there are $b^a$ choices per object and hence $b^{an}$ natural transformations in total.

## Natural transformations from constant functors

Let $\Delta_A$ and $\Delta_B$ be the constant functors from a category $\mathcal{C}$ to sets with constant values $A$ and $B$. A natural transformation $\eta:\Delta_A\Rightarrow\Delta_B$ has components $\eta_x:A\to B$ for all objects $x$. For any morphism $f:x\to y$, naturality gives $\eta_y=1_B\circ\eta_y=\eta_x\circ1_A=\eta_x$, so all components are equal. Thus a natural transformation is determined by a single function $A\to B$ and there are $|B|^{|A|}$ of them.

## Natural transformations on discrete categories with chain targets

Let $D$ be the discrete category on $n$ objects and $C$ the thin category of a chain with $m$ elements. For functors $F,G:D\to C$, a natural transformation $\alpha:F\Rightarrow G$ exists exactly when $F(i)\le G(i)$ at every object $i$, because then there is a unique component morphism $F(i)\to G(i)$. A pair of values at one object with $f\le g$ has $m(m+1)/2$ choices and the $n$ objects choose independently, so the number of ordered pairs $(F,G)$ admitting a natural transformation is $(m(m+1)/2)^n$.

## Theorem and proof sketch

**Proposition.** Natural transformations compose vertically and horizontally and this composition is associative with identity transformations.

- Proof. Given $\alpha:F\Rightarrow G$ and $\beta:G\Rightarrow H$, define $(\beta\circ\alpha)_x=\beta_x\circ\alpha_x$ for each object $x$. For a morphism $f:x\to y$, naturality of $\alpha$ and $\beta$ gives $H(f)\circ\beta_x\circ\alpha_x=\beta_y\circ G(f)\circ\alpha_x=\beta_y\circ\alpha_y\circ F(f)$, so the composite is natural. Associativity follows from associativity of morphisms in $\mathcal{D}$ and the identity transformation has components $1_{F(x)}$. Horizontal composition of natural transformations with functors is checked similarly using naturality on the component morphisms.

## Worked example

On the discrete category with 3 objects, suppose $F$ assigns a 2-element set to each object and $G$ assigns a 4-element set to each object. A component at one object is a function from a 2-element set to a 4-element set, with $4^2=16$ choices. Independence gives $16^3=4096$ natural transformations. Let $D$ be discrete on 4 objects and $C$ a chain with 3 elements. The number of ordered pairs of functors admitting a natural transformation is $(3\cdot4/2)^4=6^4=1296$.

## Counterexample and common mistake

The naturality square is not automatic. Let $F=G$ be the identity functor on $\mathbf{Set}$ and define $\alpha_X:X\to X$ to be the identity for every set $X$ except $X=\{0,1\}$, where $\alpha_X$ swaps 0 and 1. For the function $f:\{*\}\to\{0,1\}$ with $f(*)=0$, naturality requires $\alpha_{\{0,1\}}(f(*))=f(\alpha_{\{*\}}(*))$, which says $1=0$. Thus this family of components is not a natural transformation.

### Common mistake

A common mistake is to specify only the components $\alpha_x$ and forget to verify the naturality squares for every morphism. Naturality is a universal condition over all morphisms in the source, not just the objects. In a discrete category it happens to be vacuous, which makes that test case misleading for general categories.

## Related concepts

This lesson builds on covariant functors. It leads to natural isomorphisms, functor categories, the Yoneda lemma and the unit and counit of an adjunction.
