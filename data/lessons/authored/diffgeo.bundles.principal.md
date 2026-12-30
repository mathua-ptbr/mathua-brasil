# Principal G-bundles

A principal bundle is a manifold with a free proper action of a Lie group and a quotient base. Frame bundles are the principal bundles tied to vector bundles and gauge theory.

## Definition

Let $G$ be a Lie group and $M$ a smooth manifold. A principal $G$-bundle is a smooth manifold $P$ with a smooth right action of $G$ on $P$, a surjective smooth map $\pi:P\to M$ and a local trivialization around each $p\in M$: an open $U\subseteq M$ and a $G$-equivariant diffeomorphism $\pi^{-1}(U)\cong U\times G$, where $G$ acts on $U\times G$ by right translation in the second factor. The action is free (if $x\cdot g=x$ then $g=e$) and proper (the map $(x,g)\mapsto(x,x\cdot g)$ is proper). For a smooth $n$-manifold $M$, the linear frame bundle $\mathrm{GL}(M)$ has fiber $\mathrm{GL}(n,\mathbb R)$ and the orthonormal frame bundle of a Riemannian metric has fiber $\mathrm{O}(n)$.

## Theorem and proof

**Theorem.** For a principal $G$-bundle $\pi:P\to M$, the quotient $P/G$ is homeomorphic and diffeomorphic to $M$ and every fiber is a free $G$-orbit, hence diffeomorphic to $G$. The total dimension is $\dim P=\dim M+\dim G$. Local trivializations have transitions given by functions $g_{\alpha\beta}:U_\alpha\cap U_\beta\to G$ satisfying the cocycle identity. A principal bundle is trivial if and only if it admits a global smooth section. The orthonormal frame bundle of an $n$-manifold has group $\mathrm{O}(n)$ of dimension $n(n-1)/2$ and linear frame bundle group $\mathrm{GL}(n,\mathbb R)$ of dimension $n^2$.

**Proof sketch.** Local triviality identifies each fiber over $U$ with $G$ as a right $G$-space, and the quotient of each orbit is a single base point because the action is free and transitive on the fiber. Properness and freeness ensure the quotient $M=P/G$ is Hausdorff and a smooth manifold, and $\pi$ is a smooth submersion. Local trivializations give charts on $P$ whose dimensions add base and group dimensions. On overlaps, composing trivializations yields a function into $G$ because both are $G$-equivariant, and associativity gives the cocycle identity. A global section picks one point in each orbit, producing a $G$-equivariant trivialization $M\times G\cong P$; conversely a trivialization gives the identity section. The dimensions of $\mathrm{O}(n)$ and $\mathrm{GL}(n,\mathbb R)$ come from the independent entries of orthogonal and general matrices.

## Worked example

For the orthonormal frame bundle of a Riemannian 2-manifold, the fiber $\mathrm{O}(2)$ has dimension $2\cdot1/2=1$, so the total bundle has dimension $2+1=3$. For the linear frame bundle of a smooth 3-manifold, $\dim\mathrm{GL}(3,\mathbb R)=3^2=9$, and the total dimension is $3+9=12$. A nontrivial principal bundle over $S^2$ with structure group $U(1)$ is the Hopf fibration $S^3\to S^2$: its total dimension is 3, base dimension 2 and fiber dimension 1; it admits no global section because $S^3$ is not diffeomorphic to $S^2\times S^1$.

## Counterexample

A free action need not have a smooth Hausdorff quotient if properness fails. The $\mathbb R$-action on the torus $T^2$ by an irrational slope translation has dense orbits, so every orbit closure is all of $T^2$ and the orbit space has trivial topology but is not Hausdorff. It is not a principal bundle in the smooth manifold category. Also the Hopf bundle $S^3\to S^2$ is a genuine principal $U(1)$-bundle that is not globally trivial.

## Common misconceptions

A principal bundle is not always a product $M\times G$; the Hopf fibration is the standard nontrivial example. Also, the structure group acts freely on the right, and transition functions are valued in $G$ with a cocycle condition; they are not arbitrary sections of a vector bundle.

## Related concepts

Builds on vector bundles and quotient groups. It leads to associated bundles, Ehresmann connections, curvature forms and characteristic classes.
