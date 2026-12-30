# Genus of a curve

The genus of a smooth projective curve is the fundamental topological and algebraic invariant measuring its number of holes. Over the complex numbers it is the number of handles of the compact Riemann surface, and algebraically it is the dimension of the space of holomorphic differentials. For curves embedded in the plane the degree determines the genus through the quadratic formula, while singular plane models require normalization before reading geometric genus.

## Definitions and hypotheses

Let $C$ be a smooth projective curve over an algebraically closed field $k$. The genus of $C$ is defined by any of the equivalent invariants
$$g=\dim_k H^0(C,\Omega^1_C)=\dim_k H^1(C,\mathcal{O}_C)=l(K_C),$$
where $\Omega^1_C$ is the sheaf of regular differentials and $K_C$ is a canonical divisor of degree $2g-2$.

**Definition.** The arithmetic genus of a projective variety is the Euler characteristic $p_a=1-\chi(\mathcal{O}_C)$, which for a plane curve of degree $d$ equals $(d-1)(d-2)/2$. For a smooth projective curve the arithmetic genus and geometric genus agree. For a singular curve the geometric genus is the genus of its normalization and satisfies $g=p_a-\delta$, where $\delta$ is the total delta invariant of singularities.

## Theorem and proof

**Theorem.** Let $C$ be a smooth projective plane curve over an algebraically closed field with defining homogeneous polynomial of degree $d\ge1$. Then
$$g(C)=\frac{(d-1)(d-2)}{2}.$$
More generally, if $\pi:C\to C'$ is a finite separable morphism of smooth projective curves of degree $n$, the ramification divisor $R$ satisfies the Riemann-Hurwitz formula
$$2g(C)-2=n\bigl(2g(C')-2\bigr)+\deg R.$$
The canonical divisor of any smooth projective curve has degree $2g-2$, and $g\ge0$ with $g=0$ precisely for curves isomorphic to $\mathbb{P}^1$.

**Proof sketch.** For a plane curve of degree $d$, the adjunction formula computes $K_C=(-3+d)H|_C$, whose degree is $d(d-3)$. Since $\deg K_C=2g-2$, solving $2g-2=d(d-3)$ gives $g=(d-1)(d-2)/2$. The Riemann-Hurwitz formula comes from comparing the canonical divisor of $C$ with the pullback of the canonical divisor of $C'$; locally at a ramification point of index $e$ the different contributes $e-1$ to the canonical divisor, summing to $\deg R$. For genus zero, Riemann-Roch shows a degree-one divisor has a one-dimensional space of sections, which gives an isomorphism to $\mathbb{P}^1$. This derivation shows how geometry of a map controls the genus of the source.

The inequality $g\ge0$ follows because $H^0(C,\Omega^1_C)$ is a vector space, and every smooth projective curve of genus zero has a rational point over an algebraically closed field.

## Worked example and failure modes

**Worked example.** A smooth plane quartic $C=V_h(F)\subset\mathbb{P}^2_k$ of degree $d=4$ has genus
$$g=\frac{(4-1)(4-2)}{2}=\frac{3\cdot2}{2}=3.$$
Its canonical divisor has degree $2g-2=4$, which matches the adjunction value $d(d-3)=4\cdot1=4$. On the other hand, the projective line $\mathbb{P}^1$ has genus 0 and canonical degree $-2$. A smooth double cover of $\mathbb{P}^1$ branched at 6 points has, by Riemann-Hurwitz, $2g-2=2(-2)+6=2$, so $g=2$.

**Counterexample.** The plane cubic $V_h(y^2z-x^2(x+z))$ is irreducible with a node at $[0:0:1]$. Its arithmetic genus from the degree formula is $(3-1)(3-2)/2=1$, but its normalization is $\mathbb{P}^1$ of genus zero. The drop equals the delta invariant $\delta=1$ of the node. Thus the plane degree formula does not compute the geometric genus of a singular curve without subtracting delta.

**Common mistake.** A frequent error is to use the smooth plane curve genus formula for a singular plane curve or to confuse arithmetic genus with geometric genus. Another mistake is to think genus counts singular points; it counts handles or holomorphic differentials, and a rational curve can have many singularities while retaining genus zero. Always normalize first or subtract the total delta invariant.

## Related concepts

This lesson builds on curves, differentials, Riemann-Hurwitz auxiliaries and divisor theory. It leads to Riemann-Roch, canonical divisors and the classification of curves by genus.
