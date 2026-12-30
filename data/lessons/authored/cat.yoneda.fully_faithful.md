# Fully faithful Yoneda embedding

The Yoneda embedding is the prototype of a fully faithful functor: it gives a bijection between morphisms in the original category and natural transformations between representable presheaves. Full faithfulness is the nontrivial half of the Yoneda lemma and is the categorical form of the Cayley representation. This lesson proves full faithfulness, computes it on finite categories and groups and relates it to fully faithful functors between discrete categories.

## Definition and notation

A functor $F:\mathcal{C}\to\mathcal{D}$ is **fully faithful** when for every pair of objects $x,y$ the map $F_{x,y}:\operatorname{Hom}_{\mathcal{C}}(x,y)\to\operatorname{Hom}_{\mathcal{D}}(F(x),F(y))$ is bijective. The Yoneda embedding $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ sends $A$ to $\operatorname{Hom}(-,A)$ and is fully faithful.

## Fully faithful Yoneda embedding on hom-sets

Because the Yoneda embedding is fully faithful, natural transformations $y(A)\Rightarrow y(B)$ are in bijection with morphisms $A\to B$. In a finite category with $n$ objects, $k$ endomorphisms at each object and $m$ morphisms between any two distinct objects, choosing distinct objects $A$ and $B$ gives exactly $m$ natural transformations from $y(A)$ to $y(B)$. This is a direct finite check of full faithfulness.

## Fully faithful functors between discrete categories

A functor between discrete categories is fully faithful if and only if it is injective on objects. Faithfulness is automatic on discrete categories because hom-sets have at most one element and fullness forbids mapping two distinct source objects to the same target object since then the empty hom-set between them would have to map onto a singleton identity hom-set in the target. Thus fully faithful functors from an $n$-object discrete category to an $m$-object discrete category number the injections of an $n$-element set into an $m$-element set.

## Fully faithful functors between groups

View a cyclic group as a one-object category. A functor between one-object group categories is a group homomorphism and it is fully faithful exactly when the homomorphism is injective because the only hom-set is the whole group and bijectivity on that hom-set is injectivity. An injective homomorphism from the cyclic group of order $m$ to the cyclic group of order $n$ exists exactly when $m$ divides $n$ and then its generator may map to any element of order $m$ in the target group, giving the Euler totient $\varphi(m)$ functors.

## Theorem and proof sketch

**Theorem.** The Yoneda embedding is fully faithful: the map $\operatorname{Hom}(A,B)\to\operatorname{Nat}(y(A),y(B))$ given by postcomposition is a bijection.

- Proof. Given $f:A\to B$, define the natural transformation $y(f)$ with component at $X$ sending $g:X\to A$ to $f\circ g:X\to B$. Associativity of composition gives naturality. For injectivity, if $y(f)=y(f')$ then evaluating at $X=A$ on $1_A$ gives $f=f'$. For surjectivity, let $\alpha:y(A)\Rightarrow y(B)$ be a natural transformation and set $f=\alpha_A(1_A)\in\operatorname{Hom}(A,B)$. For any $g:X\to A$, the naturality square for $g$ gives $\alpha_X\circ y(A)(g)=y(B)(g)\circ\alpha_A$. Since $y(A)(g)(1_A)=1_A\circ g=g$ and $y(B)(g)(f)=f\circ g$, evaluating at $1_A$ yields $\alpha_X(g)=f\circ g$. Thus $\alpha=y(f)$.

## Worked example

On a finite category with 5 objects, 2 endomorphisms at each object and 3 morphisms between distinct objects, natural transformations y(A) to y(B) for distinct A,B number 3. Fully faithful functors from a 3-object discrete category to a 5-object discrete category number $5\cdot4\cdot3=60$. Fully faithful functors from the cyclic group $C_3$ to $C_6$ number $\varphi(3)=2$, corresponding to sending the generator to either element of order 3 in $C_6$.

## Counterexample and common mistake

A fully faithful functor need not be injective on objects when distinct objects are isomorphic. For example, let $\mathcal{C}$ be the connected groupoid with two objects $x,y$ and exactly one morphism in each hom-set, so the morphisms $x\to y$ and $y\to x$ are inverse isomorphisms. Let $\mathcal{S}$ be the one-object category with only its identity morphism. The functor sending both $x$ and $y$ to the unique object and both isomorphisms to the identity is fully faithful because it induces bijections on every hom-set, yet it identifies two distinct objects. Fully faithful functors reflect isomorphisms up to isomorphism but are injective on objects only up to isomorphism.

### Common mistake

A common mistake is to believe that a fully faithful functor must be injective on objects. The example of two isomorphic objects mapping to one representative shows that fully faithful functors need only reflect isomorphisms; the Yoneda embedding $y$ itself is injective on objects because the hom-sets $y(A)(A)$ and $y(A)(B)$ have different codomain constraints, so equality $y(A)=y(B)$ forces $A=B$.

## Related concepts

This lesson builds on the Yoneda embedding and full and faithful functors. It leads to equivalences of categories, the Cayley embedding and the embedding of any category into presheaves.
