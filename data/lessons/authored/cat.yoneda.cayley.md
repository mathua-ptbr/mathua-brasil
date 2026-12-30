# Cayley embedding via Yoneda

The classical Cayley theorem embeds every group into a symmetric group via left translation. Yoneda reveals this as a special case of the Yoneda embedding: a group viewed as a one-object category embeds into presheaves, which are group actions and the regular action gives the Cayley representation. This lesson states the Cayley embedding, counts its image and nonidentity elements and computes the index in a symmetric group.

## Definition and notation

**Cayley's theorem.** Every group $G$ embeds into the symmetric group $\operatorname{Sym}(G)$ of all permutations of its underlying set by sending $g$ to the left translation $L_g(h)=gh$.

## Cayley embedding by Yoneda

View a group $G$ as a one-object category. Its Yoneda embedding sends the unique object to the representable presheaf, which is the regular left $G$-action on the underlying set of $G$. For a finite group $G$ obtained as the direct product of cyclic groups of orders $a$ and $b$, the group has $ab$ elements, so the image subgroup of $\operatorname{Sym}(G)$ consists of $ab$ permutations.

## Image and nonidentity elements

The map $g\mapsto L_g$ is injective because $L_g(1)=g$, so the image subgroup has exactly as many elements as $G$. In the direct product of cyclic groups of orders $a$ and $b$ this gives $ab$ image elements, of which $ab-1$ are nonidentity permutations. The identity corresponds to the identity element of $G$, which acts trivially on the underlying set.

## Cosets of the Cayley image

Since the Cayley image is a subgroup of $\operatorname{Sym}(G)$ of order $|G|$ and $|\operatorname{Sym}(G)|=|G|!$, Lagrange's theorem gives the index as $|G|!/|G|=(|G|-1)!$. For a group of order $g$, the number of left cosets of the Cayley image subgroup in $\operatorname{Sym}(G)$ is therefore $(g-1)!$.

## Theorem and proof sketch

**Theorem (Cayley).** The map $g\mapsto L_g$ is an injective group homomorphism from $G$ into $\operatorname{Sym}(G)$.

- Proof. For $g,h,k\in G$, $L_g(L_h(k))=g(hk)=(gh)k=L_{gh}(k)$ by associativity, so $L_g\circ L_h=L_{gh}$. The identity element acts as the identity permutation because $1\cdot k=k$. The inverse of $L_g$ is $L_{g^{-1}}$, so each $L_g$ is a permutation. If $L_g=L_h$, then evaluating at 1 gives $g=h$, so the homomorphism is injective and its image has $|G|$ elements.

## Worked example

Let $G$ be the direct product of cyclic groups of orders 2 and 3, so $|G|=6$. The Cayley image in $\operatorname{Sym}(G)$ has 6 permutations, of which 5 are nonidentity. The symmetric group has order $6!=720$, so the subgroup has index $720/6=120=(6-1)!$.

## Counterexample and common mistake

The Cayley embedding uses left translations, not arbitrary permutations. Not every permutation of the underlying set of $G$ is a left translation: for the cyclic group $C_3=\{0,1,2\}$, the transposition swapping 1 and 2 while fixing 0 is not any translation $x\mapsto x+g$. So the image is a proper subgroup of the symmetric group when $|G|\ge3$.

### Common mistake

A common mistake is to count the image of the Cayley embedding as the order of the symmetric group rather than the order of $G$. The embedding is injective, so the image has exactly $|G|$ elements, while $|\operatorname{Sym}(G)|=|G|!$. Confusing these leads to incorrect counts of cosets and nonidentity elements.

## Related concepts

This lesson builds on the Yoneda embedding and group actions. It leads to group actions as presheaves on one-object categories, the Yoneda lemma for groups and representations of groups on sets.
