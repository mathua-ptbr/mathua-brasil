# Faithful functors

A faithful functor does not merge distinct parallel morphisms: it maps each hom-set injectively into the corresponding hom-set of the target. Faithfulness is one half of the condition for a fully faithful functor and is the property of forgetful functors in concrete categories. This lesson defines faithfulness, counts faithful functors between thin and discrete categories and shows why functors into thin categories are automatically faithful.

## Definition and notation

A functor $F:\mathcal{C}\to\mathcal{D}$ is **faithful** when for every pair of objects $x,y$ the induced map $F_{x,y}:\operatorname{Hom}_{\mathcal{C}}(x,y)\to\operatorname{Hom}_{\mathcal{D}}(F(x),F(y))$ is injective. It is **full** when every such map is surjective. A functor that is both faithful and full is **fully faithful**.

## Faithfulness as injectivity on hom-sets

Faithfulness is a condition on each hom-set separately. If the source category is discrete, every hom-set has at most the identity morphism, so every functor from a discrete category is automatically faithful. The number of functors from the discrete category on $n$ objects to the discrete category on $m$ objects is therefore simply $m^n$.

## Faithful functors between thin categories

If the source category is thin, every hom-set has at most one element, so the induced map on any hom-set is automatically injective. Hence every functor between thin categories is faithful. In particular the faithful functors from a chain of $m$ elements to a chain of $n$ elements are precisely the order-preserving maps, of which there are $\binom{m+n-1}{m}$.

## Constant functors from a chain to a discrete category

A functor from a chain with $m\ge2$ objects to a discrete category on $n$ objects must send every object to the same target object, because any nonidentity morphism $x\to y$ would otherwise have to map to a morphism between distinct objects in a discrete category, where none exists. Thus there are $n$ constant functors. Each is faithful because each source hom-set has at most one element and maps to a singleton identity hom-set, so injectivity on hom-sets holds.

## Theorem and proof sketch

**Proposition.** The composition of two faithful functors is faithful and a faithful functor reflects equality of parallel morphisms.

- Proof. Let $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{E}$ be faithful. For morphisms $f,g:x\to y$ with $(G\circ F)(f)=(G\circ F)(g)$, faithfulness of $G$ gives $F(f)=F(g)$ and faithfulness of $F$ gives $f=g$. Thus $G\circ F$ is faithful. The second statement is just the contrapositive of injectivity: if $F(f)=F(g)$ for parallel $f,g$, then $f=g$; equivalently if $f\ne g$ then $F(f)\ne F(g)$.

## Worked example

A functor from the discrete category on 3 objects to the discrete category on 5 objects has $5^3=125$ choices and all are faithful. The number of faithful functors from a 3-element chain to a 5-element chain is $\binom{3+5-1}{3}=\binom{7}{3}=35$. The number of functors from a chain of 4 objects to a discrete category on 6 objects is 6, namely the constant functors and all 6 are faithful.

## Counterexample and common mistake

The forgetful functor from the category of groups to sets is faithful because a group homomorphism is determined by its underlying function. The forgetful functor from the category of topological spaces to sets is faithful as well, even though a continuous map may fail to be injective or surjective. Faithfulness of a functor does not assert that it is injective on objects or that it reflects isomorphisms.

### Common mistake

A common mistake is to confuse faithfulness with injectivity on objects. A faithful functor can send distinct objects to the same target object. For example, a functor from a discrete two-object category to a one-object category sends both objects to the one object and is still faithful because the only hom-sets are singletons and map to the singleton identity.

## Related concepts

This lesson builds on covariant functors. It leads to full functors, fully faithful embeddings, equivalences of categories and the Yoneda embedding, which is fully faithful.
