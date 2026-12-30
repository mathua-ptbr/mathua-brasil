# Associated bundles and representations

An associated bundle twists a fixed representation space by the transition data of a principal bundle. Vector bundles themselves are associated to their frame bundles via the standard representation.

## Definition

Let $\pi:P\to M$ be a principal $G$-bundle and let $\rho:G\to\mathrm{GL}(V)$ be a smooth representation on a finite-dimensional real or complex vector space $V$. Use the right diagonal action on $P\times V$ given by
$$(p,v)\cdot g=(p\cdot g,\rho(g^{-1})v).$$
The associated bundle is the quotient
$$P\times_\rho V=(P\times V)/G,\qquad \pi_\rho([p,v])=\pi(p).$$
Its fiber over $p\in M$ is isomorphic to $V$ and its rank is $\dim V$. Examples include the original vector bundle associated to its frame bundle via the standard representation and the adjoint bundle associated via the adjoint representation.

## Theorem and proof

**Theorem.** The associated bundle $P\times_\rho V\to M$ is a smooth vector bundle of rank $\dim V$ and total dimension $\dim M+\dim V$. If local trivializations of $P$ have transition functions $g_{\alpha\beta}:U_\alpha\cap U_\beta\to G$, the transition functions of the associated bundle are $\rho(g_{\alpha\beta}):U_\alpha\cap U_\beta\to\mathrm{GL}(V)$. Smooth sections of the associated bundle correspond bijectively to smooth equivariant functions $f:P\to V$ satisfying $f(p\cdot g)=\rho(g^{-1})f(p)$. The tensor product and dual of associated bundles correspond to tensor product and dual representations.

**Proof sketch.** The quotient by a free proper action is a smooth manifold and the projection is a submersion. Over a trivializing open $U\subseteq M$ with $P|_U\cong U\times G$, the map $U\times V\to (P\times_\rho V)|_U$ given by $(x,v)\mapsto[(x,e),v]$ is a smooth bijection and linear on fibers; it gives a local trivialization. On overlaps, transition maps are exactly $\rho(g_{\alpha\beta})$, and the cocycle identity carries over under the homomorphism $\rho$. Since $G$ acts by linear transformations on $V$, the fiber transition maps lie in $\mathrm{GL}(V)$, proving it is a vector bundle. A section $s(x)=[p,v]$ is well defined exactly when changing the lift $p$ by right multiplication $g$ changes $v$ by $\rho(g^{-1})$, which is equivariance. Total dimension adds base and fiber dimensions by local triviality.

## Worked example

Take the oriented orthonormal frame bundle of an oriented Riemannian 3-manifold, with structure group $\mathrm{SO}(3)$. The standard representation on $V=\mathbb R^3$ has dimension 3, and the associated bundle is the tangent bundle $TM$, whose total dimension is $3+3=6$. The adjoint representation of $\mathrm{SO}(3)$ has dimension 3, giving an associated bundle of rank 3 and total dimension 6. For a rank-two complex representation $\rho$ on $V=\mathbb C^2$ of real dimension 4 over a base of dimension 3, the associated real vector bundle has total dimension $3+4=7$.

## Counterexample

Different representations of the same structure group can produce nonisomorphic associated bundles of the same rank. Over the circle $S^1$ with structure group $\mathbb Z_2$, the trivial representation on $\mathbb R^1$ gives the trivial line bundle, while the sign representation $\rho(-1)=-1$ gives the nontrivial Möbius real line bundle. Both fibers are one-dimensional, but one bundle is trivial and the other is not.

## Common misconceptions

The fiber of an associated bundle is the representation space $V$, not the group $G$. The equivariance condition includes the inverse $\rho(g^{-1})$ depending on the right-action convention, and dropping the inverse breaks the cocycle. Also, the rank of the associated bundle is $\dim V$ even when the principal bundle is nontrivial.

## Related concepts

Builds on principal bundles and representation theory. It leads to connections on associated bundles, gauge transformations, holonomy representations and Chern-Weil forms.
