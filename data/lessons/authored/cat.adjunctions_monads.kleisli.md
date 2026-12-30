# Kleisli category of a monad

Every monad gives rise to a Kleisli category whose morphisms are Kleisli arrows, mapping an object to a monad-wrapped target. Composition uses the monad multiplication to flatten nested layers and the free adjunction associated to the monad factors through this category. This lesson defines Kleisli morphisms, counts them for the powerset and reader monads and computes composable Kleisli pairs.

## Definition and notation

Given a monad $(T,\eta,\mu)$ on $\mathcal{C}$, the **Kleisli category** $\mathcal{C}_T$ has the same objects as $\mathcal{C}$. A morphism from $X$ to $Y$ in $\mathcal{C}_T$ is a morphism $f:X\to T(Y)$ in $\mathcal{C}$. The identity on $X$ is $\eta_X:X\to T(X)$ and composition of $f:X\to T(Y)$ with $g:Y\to T(Z)$ is $g\star f=\mu_Z\circ T(g)\circ f:X\to T(Z)$.

## Kleisli morphisms

In the Kleisli category of the covariant powerset monad $T=\mathcal{P}$, a morphism from $A$ to $B$ is a function $A\to\mathcal{P}(B)$, equivalently a relation from $A$ to $B$. If $A$ has $a$ elements and $B$ has $b$ elements, $\mathcal{P}(B)$ has $2^b$ elements, so there are $(2^b)^a=2^{ab}$ Kleisli morphisms from $A$ to $B$.

## Kleisli composition in the powerset monad

Composition of two relations $A\to B$ and $B\to C$ is relational composition. The number of composable Kleisli pairs from $A$ to $B$ and then $B$ to $C$ is the product of the numbers of morphisms at each leg. If $|A|=a$, $|B|=b$ and $|C|=c$, there are $2^{ab}$ morphisms $A\to B$ and $2^{bc}$ morphisms $B\to C$, so the number of ordered composable pairs is $2^{ab}\cdot2^{bc}=2^{b(a+c)}$.

## Kleisli category of the reader monad

For the reader monad $T(Y)=Y^A$ with $|A|=a$, a Kleisli morphism from $X$ to $Y$ is a function $X\to Y^A$, equivalently a function $X\times A\to Y$. If $|X|=x$ and $|Y|=y$, then $|Y^A|=y^a$ and there are $(y^a)^x=y^{ax}$ Kleisli morphisms from $X$ to $Y$.

## Theorem and proof sketch

**Proposition.** The Kleisli category $\mathcal{C}_T$ is a category and the unit and multiplication laws of the monad are exactly the identity and associativity laws of Kleisli composition.

- Proof. The identity law $f\star\eta_X=\mu_Y\circ T(f)\circ\eta_X=f$ follows from the naturality of $\eta$ and the right unit law $\mu\circ T\eta=1$. Similarly $\eta_Y\star f=\mu_Y\circ T(\eta_Y)\circ f=f$ uses naturality of $\eta$ and the left unit law $\mu\circ\eta T=1$. Associativity $(h\star g)\star f=h\star(g\star f)$ expands to the associativity law of $\mu$ together with naturality of $\mu$: both sides are $\mu_Z\circ\mu_{T(Z)}\circ T^2(h)\circ T(g)\circ f$ up to the monad associativity equation. Thus the Kleisli data form a category.

## Worked example

For the powerset monad with $|A|=2$, $|B|=3$ and $|C|=2$, there are $2^{2\cdot3}=2^6=64$ Kleisli morphisms $A\to B$ and $2^{3\cdot2}=2^6=64$ morphisms $B\to C$, giving $64^2=4096=2^{12}$ composable pairs. For the reader monad with $|X|=2$, $|A|=3$ and $|Y|=2$, there are $2^{2\cdot3}=2^6=64$ Kleisli morphisms from $X$ to $Y$.

## Counterexample and common mistake

The Kleisli category is not generally equivalent to the Eilenberg-Moore category unless the monad satisfies special conditions. For the powerset monad, Kleisli morphisms are relations while Eilenberg-Moore algebras are complete join-semilattices, so the two categories have different objects and are not equivalent. They are related by the comparison functor from Kleisli to Eilenberg-Moore.

### Common mistake

A common mistake is to define Kleisli composition as ordinary composition $g\circ f$. Since $f$ lands in $T(Y)$ and $g$ expects an input in $Y$, the composite is not even typed; one must apply $T(g)$ to get $T(T(Z))$ and then flatten with $\mu_Z$. Omitting the multiplication step leaves a value in $T(T(Z))$ instead of $T(Z)$.

## Related concepts

This lesson builds on monads and adjunctions. It leads to Eilenberg-Moore categories, the Kleisli adjunction, the comparison theorem and the categorical semantics of computations.
