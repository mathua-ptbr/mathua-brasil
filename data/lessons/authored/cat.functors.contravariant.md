# Contravariant functors

A contravariant functor reverses the direction of arrows and exchanges the order of composition. It is the same as a covariant functor out of the opposite category, so all covariant statements have contravariant duals. This lesson states the definition, computes contravariant functors between thin categories and discrete categories and relates them to presheaves and opposite groups.

## Definition and notation

A **contravariant functor** $F:\mathcal{C}\to\mathcal{D}$ assigns an object $F(x)$ to each object and a morphism $F(f):F(y)\to F(x)$ to each morphism $f:x\to y$. It satisfies $F(1_x)=1_{F(x)}$ and $F(g\circ f)=F(f)\circ F(g)$ whenever $g\circ f$ is defined. Equivalently, $F$ is a covariant functor $\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$.

## Contravariant functors reverse composition

Because $F$ reverses arrows, the composite $g\circ f$ in $\mathcal{C}$ maps to $F(f)\circ F(g)$ in $\mathcal{D}$. A contravariant functor between thin categories is an order-reversing map: if $x\le y$ then there is a morphism $x\to y$, so there must be a morphism $F(y)\to F(x)$, meaning $F(y)\le F(x)$. Reversing the target chain turns order-reversing maps into order-preserving maps, so the number from an $m$-element chain to an $n$-element chain is $\binom{m+n-1}{m}$.

## Contravariant functors on discrete categories

The opposite of a discrete category is the same discrete category, so a contravariant functor from the discrete category on $n$ objects to the discrete category on $m$ objects is simply an assignment of one target object to each source object. There are $m^n$ such contravariant functors. This is a useful check that contravariance only affects arrow directions, not the freedom of object assignments.

## Contravariant functors between cyclic monoids

Viewing cyclic groups $C_m$ and $C_n$ as one-object categories, a contravariant functor $C_m\to C_n$ is a monoid homomorphism from $C_m^{\mathrm{op}}$ to $C_n$. For a cyclic group the opposite is isomorphic to the group itself via inversion, which is an isomorphism because cyclic groups are abelian. The number of functors is therefore still $\gcd(m,n)$, matching the covariant count in this commutative setting.

## Theorem and proof sketch

**Proposition.** A contravariant functor $F:\mathcal{C}\to\mathcal{D}$ is the same datum as a covariant functor $\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$ and it preserves isomorphisms by sending them to isomorphisms in the reverse direction.

- Proof. Define $\widetilde{F}:\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$ to agree with $F$ on objects. A morphism $f:x\to y$ in $\mathcal{C}^{\mathrm{op}}$ is a morphism $f:y\to x$ in $\mathcal{C}$ and $F$ gives a morphism $F(f):F(x)\to F(y)$ in $\mathcal{D}$, which has the correct direction for $\widetilde{F}$ since $\widetilde{F}(x)=F(x)$ and $\widetilde{F}(y)=F(y)$. For composable arrows in $\mathcal{C}^{\mathrm{op}}$ the order of composition is reversed in $\mathcal{C}$, so the contravariant composition law $F(g\circ f)=F(f)\circ F(g)$ becomes the covariant composition law for $\widetilde{F}$ and $F(1_x)=1_{F(x)}$ gives preservation of identities. If $f$ has inverse $g$, the equations $F(g)\circ F(f)=F(f\circ g)=1_{F(x)}$ and $F(f)\circ F(g)=F(g\circ f)=1_{F(y)}$ show that $F$ sends isomorphisms to isomorphisms with reversed direction.

## Worked example

A contravariant functor from a chain of 3 elements to a chain of 4 elements is an order-reversing map. Its number is $\binom{3+4-1}{3}=\binom{6}{3}=20$. A contravariant functor from the discrete category on 4 objects to the discrete category on 3 objects has $3^4=81$ choices. A contravariant functor between cyclic groups $C_6$ and $C_9$ as one-object categories has $\gcd(6,9)=3$ choices.

## Counterexample and common mistake

On the category of sets the inverse-image construction $X\mapsto\mathcal{P}(X)$, sending a function $f:X\to Y$ to the preimage map $f^{-1}:\mathcal{P}(Y)\to\mathcal{P}(X)$, is a genuine contravariant functor. The direct-image construction sends $f:X\to Y$ to $f[\cdot]:\mathcal{P}(X)\to\mathcal{P}(Y)$ and is covariant. Trying to make a single functor send $f$ sometimes to direct image and sometimes to inverse image destroys composition unless one restricts to bijections.

### Common mistake

A frequent mistake is to write $F(g\circ f)=F(g)\circ F(f)$ for a contravariant functor. Reversing arrows reverses composition, so the correct law is $F(g\circ f)=F(f)\circ F(g)$. Writing the composition in the wrong order causes errors when computing composites in presheaves and opposite categories.

## Related concepts

This lesson builds on covariant functors and opposite categories. It leads to presheaves, contravariant hom functors, the Yoneda lemma and the category of elements.
