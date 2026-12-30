# Functor categories

Given categories $\mathcal{C}$ and $\mathcal{D}$, the functor category $[\mathcal{C},\mathcal{D}]$ has functors as objects and natural transformations as morphisms. It packages all functors and all coherent comparisons between them into one category. This lesson defines the functor category, counts its objects and morphisms on discrete and thin categories and studies its isomorphisms.

## Definition and notation

For categories $\mathcal{C}$ and $\mathcal{D}$, the **functor category** $[\mathcal{C},\mathcal{D}]$ has as objects all functors $F:\mathcal{C}\to\mathcal{D}$. A morphism from $F$ to $G$ is a natural transformation $\alpha:F\Rightarrow G$, with composition given by vertical composition of natural transformations and identity morphisms given by identity natural transformations. When $\mathcal{D}=\mathbf{Set}$, the functor category $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ is the category of presheaves on $\mathcal{C}$.

## Objects of a functor category

Objects of $[\mathcal{C},\mathcal{D}]$ are functors. If both categories are discrete with $n$ and $m$ objects, a functor is an arbitrary assignment of one of the $m$ target objects to each of the $n$ source objects, so the functor category has $m^n$ objects. There are no nontrivial morphism constraints because the source has only identities.

## Natural transformations as morphisms

Morphisms in a functor category are natural transformations. Let $D$ be the discrete category on $n$ objects and $C$ the thin category of a chain with $m$ elements. A morphism $F\to G$ in $[D,C]$ is a natural transformation, which chooses for each of the $n$ objects a pair of values $f\le g$ in the chain. There are $m(m+1)/2$ such pairs per object and the choices are independent, so the functor category has $(m(m+1)/2)^n$ morphisms in total.

## Isomorphisms in a functor category

Isomorphisms in $[D,C]$ are natural isomorphisms. Since $C$ is a thin category, its only isomorphisms are identities, so a natural isomorphism $F\to G$ forces $F=G$ and is the identity transformation. Every object has exactly one automorphism and there are no isomorphisms between distinct objects. Since there are $m^n$ objects, the functor category has exactly $m^n$ isomorphisms in total.

## Theorem and proof sketch

**Proposition.** The functor category $[\mathcal{C},\mathcal{D}]$ is a category and its isomorphisms are precisely the natural isomorphisms.

- Proof. Composition of natural transformations is associative and has identity components $1_{F(x)}$, so the category axioms hold. If a natural transformation $\alpha:F\Rightarrow G$ is an isomorphism in $[\mathcal{C},\mathcal{D}]$, it has a natural inverse $\beta$ and evaluating at each object shows every component $\alpha_x$ is an isomorphism. Conversely if every component is an isomorphism, the componentwise inverses assemble into a natural transformation by the same calculation as in the theorem on natural isomorphisms, so $\alpha$ is invertible in the functor category.

## Worked example

For discrete $D$ on 3 objects and discrete $E$ on 4 objects, the functor category $[D,E]$ has $4^3=64$ objects and only identity morphisms. For $D$ discrete on 2 objects and $C$ a chain of 3 elements, $[D,C]$ has $3^2=9$ objects and $(3\cdot4/2)^2=6^2=36$ morphisms in total, of which 9 are identities and 9 are isomorphisms.

## Counterexample and common mistake

The functor category $[\mathbf{Set},\mathbf{Set}]$ is not thin and morphisms in a functor category are not arbitrary families. Let $F=G$ be the identity functor on $\mathbf{Set}$ and define $\alpha_X:X\to X$ to be the identity for every set $X$ except $X=\{0,1\}$, where $\alpha_X$ swaps 0 and 1. Take the function $f:\{*\}\to\{0,1\}$ with $f(*)=0$. Naturality would require $\alpha_{\{0,1\}}(f(*))=f(\alpha_{\{*\}}(*))$, which says $1=0$, a contradiction. Hence this family of components is not a natural transformation.

### Common mistake

A common mistake is to treat morphisms in a functor category as arbitrary families of morphisms in the target. A family $(\alpha_x)$ is a morphism only if every naturality square commutes. On a discrete source category the naturality condition happens to be empty, which can hide this requirement in simple examples.

## Related concepts

This lesson builds on natural transformations and functor categories. It leads to the Yoneda embedding, presheaf categories, equivalences of categories and the definition of adjoint functors via natural isomorphisms of hom-functors.
