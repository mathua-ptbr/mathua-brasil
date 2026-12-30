# Opposite categories

Every category has a formal opposite category in which all arrows are reversed. The opposite construction turns covariant reasoning into contravariant reasoning and doubles every universal property with a dual statement. This lesson defines the opposite category, computes its morphism counts and shows how monomorphisms and epimorphisms exchange roles under duality.

## Definition and notation

Let $\mathcal{C}$ be a category. The **opposite category** $\mathcal{C}^{\mathrm{op}}$ has the same objects as $\mathcal{C}$ and for objects $x,y$ one sets $\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(x,y)=\operatorname{Hom}_{\mathcal{C}}(y,x)$. Composition is reversed: if $f\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(x,y)$ and $g\in\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(y,z)$, then $g\circ_{\mathrm{op}}f$ corresponds to $f\circ_{\mathcal{C}}g$. Identities stay the same.

## Duality and the opposite category

The opposite category preserves the number of morphisms. A finite category with $n$ objects, $k$ endomorphisms per object and $m$ morphisms in each hom-set between distinct objects has $nk+n(n-1)m$ morphisms and its opposite has the same count because reversal is a bijection on arrows and exchanges $\operatorname{Hom}(x,y)$ with $\operatorname{Hom}(y,x)$. Taking the opposite twice returns the original category: $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}}=\mathcal{C}$.

## Monomorphisms and epimorphisms dualize

A morphism $f$ is a monomorphism in $\mathcal{C}^{\mathrm{op}}$ exactly when $f$ is an epimorphism in $\mathcal{C}$ and vice versa. For $\mathbf{Set}^{\mathrm{op}}$ this means a morphism from an object $A$ to an object $B$, which is a function $B\to A$ in $\mathbf{Set}$, is epi in $\mathbf{Set}^{\mathrm{op}}$ exactly when that function $B\to A$ is injective. Hence epimorphisms from an $n$-element object $A$ to an $m$-element object $B$ in $\mathbf{Set}^{\mathrm{op}}$ number the injections from an $m$-element set to an $n$-element set.

## Composition in the opposite category

Composable pairs in the opposite category correspond bijectively to composable pairs in the original category by reversing the order of the two arrows. If a finite category has $n$ objects and $k$ morphisms in each hom-set between distinct objects, then a composable pair of nonidentity morphisms through three distinct objects is determined by an ordered triple of objects and two morphism choices. The count $n(n-1)(n-2)k^2$ is therefore unchanged in the opposite category.

## Theorem and proof sketch

**Theorem.** For any objects $x,y$ in a category, $f:x\to y$ is an isomorphism in $\mathcal{C}$ if and only if the corresponding morphism $y\to x$ is an isomorphism in $\mathcal{C}^{\mathrm{op}}$.

- Proof. If $g\circ f=1_x$ and $f\circ g=1_y$ in $\mathcal{C}$, then in $\mathcal{C}^{\mathrm{op}}$ the reversed arrows satisfy $f\circ_{\mathrm{op}}g=1_y$ and $g\circ_{\mathrm{op}}f=1_x$, because composition is reversed. Thus the reversed arrow is an isomorphism. Applying the same argument to $\mathcal{C}^{\mathrm{op}}$ proves the converse since $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}}=\mathcal{C}$.

## Worked example

In $\mathbf{Set}^{\mathrm{op}}$ take an object $A$ with 4 elements and an object $B$ with 2 elements. An epimorphism from $A$ to $B$ in $\mathbf{Set}^{\mathrm{op}}$ is an injection from the 2-element set $B$ into the 4-element set $A$. The number is $4\cdot 3=12$. In the opposite of a finite category with 5 objects and 2 morphisms in each hom-set between distinct objects, a composable pair on three distinct objects can be chosen in $5\cdot 4\cdot 3\cdot 2\cdot 2=240$ ways.

## Counterexample and common mistake

The opposite of a poset category is the poset with the reverse order. It is a common error to think that passing to the opposite category changes the objects or adds new morphisms. In a chain $1<2<3$ the opposite chain has arrows $3\to2\to1$, but the same three objects and the same six morphisms; only the direction of each nonidentity arrow changes.

### Common mistake

Students often treat $\mathcal{C}^{\mathrm{op}}$ as if composition were kept in the same order. Reversing the arrows also reverses the order of composition, so if $f:x\to y$ and $g:y\to z$ in $\mathcal{C}$, the composite in $\mathcal{C}^{\mathrm{op}}$ is the reversed $g\circ f$ going from $z$ to $x$. Paying attention to this order prevents sign and direction errors in duality arguments.

## Related concepts

This lesson builds on categories and composition. It leads to contravariant functors, hom functors, duality between products and coproducts and the dual notions of equalizer and coequalizer.
