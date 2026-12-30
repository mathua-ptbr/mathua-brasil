# Eilenberg-Moore category

The Eilenberg-Moore category of a monad consists of algebras for that monad and their homomorphisms. Free algebras are images of sets under the monad and the free-forgetful adjunction between algebras and the base category induces the monad. This lesson defines Eilenberg-Moore algebras, counts the underlying sets of free algebras for the powerset and reader monads and counts algebra homomorphisms between free algebras.

## Definition and notation

For a monad $(T,\eta,\mu)$ on a category $\mathcal{C}$, a **T-algebra** is an object $X$ together with a morphism $a:T(X)\to X$ satisfying $a\circ\eta_X=1_X$ and $a\circ\mu_X=a\circ T(a)$. A morphism of algebras from $(X,a)$ to $(Y,b)$ is a morphism $f:X\to Y$ in $\mathcal{C}$ with $f\circ a=b\circ T(f)$. The **Eilenberg-Moore category** $\mathcal{C}^T$ has T-algebras as objects and algebra morphisms as morphisms.

## Free Eilenberg-Moore algebras

For any object $X$, the pair $(T(X),\mu_X)$ is the free T-algebra on $X$. For the covariant powerset monad on sets, the free algebra on an $n$-element set is $(\mathcal{P}(X),\cup)$, whose underlying set is the power set of $X$ and therefore has $2^n$ elements. The unit $\eta_X$ sends $x$ to the singleton $\{x\}$ and the algebra structure is union of families of subsets.

## The reader monad algebra cardinality

For the reader monad $T(X)=X^A$ with $|A|=a$, the free algebra on an $n$-element set $X$ is the set $X^A$ of functions from $A$ to $X$, with evaluation as algebra structure. It has $n^a$ elements. The algebra laws express that evaluation at the diagonal is associative and that constant functions are units for the evaluation operation.

## Algebra homomorphisms between free algebras

By the free-forgetful adjunction between $\mathcal{C}^T$ and $\mathcal{C}$, algebra homomorphisms from the free algebra $T(X)$ to the free algebra $T(Y)$ are in bijection with arbitrary morphisms $X\to U(T(Y))=T(Y)$ in $\mathcal{C}$. For the powerset monad, with $|X|=a$ and $|Y|=b$, such a morphism is a function $X\to\mathcal{P}(Y)$. Since $|\mathcal{P}(Y)|=2^b$, there are $(2^b)^a=2^{ab}$ algebra homomorphisms from $F(X)$ to $F(Y)$.

## Theorem and proof sketch

**Proposition.** Free T-algebras $(T(X),\mu_X)$ satisfy the algebra laws and the free-forgetful adjunction between $\mathcal{C}^T$ and $\mathcal{C}$ induces the monad $T$. Moreover $\operatorname{Hom}_{\mathcal{C}^T}(T(X),T(Y))\cong\operatorname{Hom}_{\mathcal{C}}(X,T(Y))$.

- Proof. The unit law for $(T(X),\mu_X)$ is $\mu_X\circ\eta_{T(X)}=1_{T(X)}$, which is one of the monad unit laws. The associativity law is $\mu_X\circ\mu_{T(X)}=\mu_X\circ T(\mu_X)$, which is the monad associativity law. Thus $(T(X),\mu_X)$ is an algebra. The forgetful functor $U:\mathcal{C}^T\to\mathcal{C}$ sends $(X,a)$ to $X$ and a free functor $F$ sends $X$ to $(T(X),\mu_X)$; $F\dashv U$ is witnessed by the bijection sending an algebra homomorphism $h:(T(X),\mu_X)\to(Y,b)$ to $h\circ\eta_X:X\to Y$, with inverse $g\mapsto b\circ T(g)$. Composing $U\circ F$ gives $T$, so the induced monad is the original one. The hom-set formula for free algebras is the same adjunction bijection.

## Worked example

For the powerset monad on an $n=4$ element set, the free algebra has $2^4=16$ elements. For the reader monad with $|A|=2$ and an $n=3$ element set, the free algebra has $3^2=9$ elements. Between free algebras on a 2-element set and a 3-element set for the powerset monad there are $2^{2\cdot3}=2^6=64$ algebra homomorphisms.

## Counterexample and common mistake

Not every T-algebra structure on a set is free. For the powerset monad, a finite T-algebra structure on a set $X$ is essentially a sup-lattice structure and many such structures exist on a fixed underlying set; only the free algebra $(\mathcal{P}(X),\cup)$ is free on the generator set $X$. Being an algebra is weaker than being free and the forgetful functor from algebras to sets is not an equivalence.

### Common mistake

A common mistake is to think that every object of the base category underlies a unique T-algebra. For the powerset monad there can be multiple distinct union-semilattice structures on the same set, so the Eilenberg-Moore category is not simply a category with the same objects as the base. The algebra structure $a:T(X)\to X$ is extra data that must satisfy the laws.

## Related concepts

This lesson builds on monads and adjunctions. It leads to the comparison functor from Kleisli to Eilenberg-Moore, monadic adjunctions, algebraic theories and universal algebra.
