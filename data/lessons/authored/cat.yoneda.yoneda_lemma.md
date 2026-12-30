# The Yoneda lemma

The Yoneda lemma is the foundational computation of category theory: natural transformations out of a representable functor are determined by a single element of the target functor at the representing object. It turns questions about natural transformations into questions about sets and elements. This lesson states both covariant and contravariant forms, proves the bijection and applies it to representable functors and hom-sets.

## Definition and notation

**Yoneda lemma.** Let $\mathcal{C}$ be a locally small category, let $F:\mathcal{C}\to\mathbf{Set}$ be a functor and let $A$ be an object of $\mathcal{C}$. There is a natural bijection $$\operatorname{Nat}(\operatorname{Hom}(A,-),F)\cong F(A)$$ sending a natural transformation $\alpha$ to $\alpha_A(1_A)$ and an element $u\in F(A)$ to the natural transformation with components $\alpha_X(f)=F(f)(u)$.

## The Yoneda bijection

The two maps are inverse. If $u\in F(A)$ produces $\alpha$, then $\alpha_A(1_A)=F(1_A)(u)=u$. If $\alpha$ is a natural transformation and $u=\alpha_A(1_A)$, then for $f:A\to X$ naturality of $\alpha$ on $f$ gives $\alpha_X(f)=\alpha_X(f\circ1_A)=F(f)\circ\alpha_A(1_A)=F(f)(u)$. Thus the data of a natural transformation is exactly one element of $F(A)$. In particular, for $F(X)=X^k$ on sets and an $n$-element set $A$, the number of natural transformations is $n^k$.

## Contravariant Yoneda for presheaves

For a presheaf $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ there is an analogous bijection $\operatorname{Nat}(\operatorname{Hom}(-,A),F)\cong F(A)$. For example, let $F(X)$ be the set of $m$-tuples of subsets of $X$; this is contravariant because a function $X\to Y$ pulls subsets back. For an $n$-element set $A$, $\mathcal{P}(A)$ has $2^n$ subsets, so $F(A)$ has $(2^n)^m=2^{nm}$ elements and there are $2^{nm}$ natural transformations from $\operatorname{Hom}(-,A)$ to $F$.

## Natural transformations between representables

Taking $F=\operatorname{Hom}(B,-)$ gives $\operatorname{Nat}(\operatorname{Hom}(A,-),\operatorname{Hom}(B,-))\cong\operatorname{Hom}(B,A)$. Natural transformations therefore correspond to functions from $B$ to $A$. With $|A|=a$ and $|B|=b$ in finite sets, there are $a^b$ such transformations. This is Yoneda's explanation of the full faithfulness of the Yoneda embedding.

## Theorem and proof sketch

**Theorem (proof of the Yoneda lemma).** For every functor $F:\mathcal{C}\to\mathbf{Set}$ and object $A$, evaluation at the identity gives a bijection $\operatorname{Nat}(\operatorname{Hom}(A,-),F)\cong F(A)$, natural in $A$ and $F$.

- Proof. Define $\Phi(\alpha)=\alpha_A(1_A)$ and $\Psi(u)=\alpha^{(u)}$ where $\alpha^{(u)}_X(f)=F(f)(u)$. For $u\in F(A)$, $\Phi(\Psi(u))=F(1_A)(u)=u$. For a natural transformation $\alpha$ and any $f:A\to X$, naturality says $\alpha_X(f)=\alpha_X(f\circ1_A)=F(f)(\alpha_A(1_A))=F(f)(\Phi(\alpha))$, so $\alpha=\Psi(\Phi(\alpha))$. Hence $\Phi$ and $\Psi$ are inverse bijections. Naturality in $A$ and $F$ follows directly from the formula $\alpha_X(f)=F(f)(u)$ and is checked by composing with morphisms and natural transformations.

## Worked example

In $\mathbf{Set}$ let $F(X)=X^2$ and let $A$ have 5 elements. Then $F(A)$ has $5^2=25$ elements, so there are 25 natural transformations from $\operatorname{Hom}(A,-)$ to $F$. For the presheaf of 2-tuples of subsets, with $A$ a 3-element set, $F(A)$ has $(2^3)^2=64$ elements, so there are 64 natural transformations from $\operatorname{Hom}(-,A)$ to $F$. Natural transformations from $\operatorname{Hom}(A,-)$ to $\operatorname{Hom}(B,-)$ number $4^3=64$ when $|A|=4$ and $|B|=3$.

## Counterexample and common mistake

The Yoneda bijection requires a covariant functor for the covariant hom and a contravariant functor for the contravariant hom. Trying to apply the covariant formula to $\operatorname{Hom}(-,A)$ gives the wrong variance and an incorrect count. Also the lemma computes natural transformations into any functor $F$, not only natural isomorphisms; those require an additional universal element condition.

### Common mistake

A common mistake is to confuse the two sides and think the number of natural transformations is the cardinality of $F$ at the domain of a component. The correct set is $F(A)$ where $A$ is the fixed argument representing the hom functor. For $\operatorname{Hom}(A,-)$ the count is $|F(A)|$, not $|F(X)|$ for another object $X$.

## Related concepts

This lesson builds on representable functors and natural transformations. It leads to the Yoneda embedding, universal elements, adjunctions and the fully faithful embedding of any category into presheaves.
