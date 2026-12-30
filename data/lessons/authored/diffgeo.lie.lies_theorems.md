# Lie's three theorems

Lie's three theorems connect finite-dimensional Lie algebras, simply connected Lie groups and arbitrary connected Lie groups. They make Lie theory an equivalence of local categories and classify connected groups up to quotient by discrete central subgroups.

## Definition

A finite-dimensional real Lie algebra $\mathfrak g$ is a finite-dimensional real vector space with a bilinear alternating bracket satisfying the Jacobi identity. Lie's three theorems, in the modern numbering, state:
(1) every finite-dimensional Lie algebra $\mathfrak g$ is the Lie algebra of a unique simply connected Lie group $\widetilde G$;
(2) if $G$ is simply connected, every Lie algebra homomorphism $\mathfrak g\to\mathfrak h$ integrates uniquely to a Lie group homomorphism $G\to H$;
(3) every connected Lie group $G$ is isomorphic to a quotient $\widetilde G/N$ of its simply connected universal cover by a discrete central subgroup $N$.
The statements assume finite-dimensional real Lie algebras and smooth Lie groups; complex versions are obtained by restriction of scalars.

## Theorem and proof

**Theorem.** The Lie functor gives an equivalence between finite-dimensional real Lie algebras and simply connected Lie groups, with inverse given by Lie's third theorem construction. For a Lie algebra $\mathfrak g$ of dimension $n$ and an ideal $\mathfrak h$ of dimension $k$, the quotient Lie algebra $\mathfrak g/\mathfrak h$ integrates to a quotient Lie group of dimension $n-k$. Every connected Lie group with Lie algebra $\mathfrak g$ is a quotient $\widetilde G/N$ where $N$ is a discrete central subgroup contained in the center of $\widetilde G$; the possible connected groups with a fixed Lie algebra are classified by subgroups of the center of the universal cover. A Lie bracket on an $n$-dimensional vector space is specified by structure constants $C^k{}_{ij}$ satisfying antisymmetry and the Jacobi identity, with $n^3$ raw slots before antisymmetry.

**Proof sketch.** For Lie's third theorem one constructs a local Lie group on a neighborhood of 0 in $\mathfrak g$ using the Baker-Campbell-Hausdorff series, which converges near the origin and satisfies the local group axioms because of the Jacobi identity. This local group can be globalized by the standard monodromy or Frobenius construction on the space of paths in $\mathfrak g$ modulo locally flat homotopy, producing a simply connected Lie group $\widetilde G$ with Lie algebra $\mathfrak g$. Uniqueness follows because on a simply connected domain a local homomorphism extends uniquely by path lifting. For the second theorem, the same local BCH map gives a local homomorphism on a neighborhood of the identity in $G$, and simple connectedness removes monodromy so it extends globally; uniqueness follows from generation by any neighborhood. For the third theorem, the universal cover $\widetilde G\to G$ of a connected Lie group has kernel equal to $\pi_1(G)$, which is discrete; because the covering map is a group homomorphism, its kernel is normal, and since it is discrete it lies in the center of the connected group $\widetilde G$. The quotient dimension formula is rank-nullity for Lie algebras and manifolds. Structure constants count follows because a bracket is determined by its values on basis pairs.

## Worked example

The abelian Lie algebra $\mathbb R^n$ integrates to the simply connected group $(\mathbb R^n,+)$ of dimension $n$. Quotienting by the lattice $\mathbb Z^n$ gives the torus $T^n$; quotienting $\mathbb R$ by $2\mathbb Z$ gives a circle of circumference 2, isomorphic to $S^1$ as a Lie group. The Lie algebra $\mathfrak{sl}(2,\mathbb R)$ has dimension 3 and integrates to the simply connected universal cover of $\mathrm{SL}(2,\mathbb R)$. For an ideal of dimension 2 in a 5-dimensional Lie algebra, the quotient Lie algebra has dimension $5-2=3$. On a 3-dimensional vector space, a raw bracket array has $3^3=27$ slots before antisymmetry imposes relations.

## Counterexample

The same Lie algebra can integrate to nonisomorphic connected Lie groups. The abelian Lie algebra $\mathbb R$ is the Lie algebra of both $\mathbb R$ and $S^1$, and the Lie algebra $\mathfrak{su}(2)\cong\mathfrak{so}(3)$ integrates to both the simply connected group $\mathrm{SU}(2)$ and the quotient $\mathrm{SO}(3)$. Thus uniqueness in Lie's third theorem requires the group to be simply connected, and a Lie algebra homomorphism may integrate on the universal cover but not descend to a nontrivial quotient.

## Common misconceptions

Lie's theorems do not say that every connected Lie group is simply connected; quotients by discrete central subgroups are common. The numbering of the three theorems varies across textbooks, so one must state the content rather than rely only on the numeral. Also, integrating a Lie algebra homomorphism on a quotient group requires compatibility with the covering kernel, not merely its existence on the universal cover.

## Related concepts

Builds on Lie homomorphisms and Lie algebras. It leads to the classification of compact Lie groups, representation theory and homogeneous spaces.
