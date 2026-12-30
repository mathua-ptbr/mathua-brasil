# Segre embeddings

The Segre embedding places a product of two projective spaces inside a single projective space by multiplying homogeneous coordinates. It converts a product variety into a projective variety whose coordinate ring is the tensor product of the two graded coordinate rings. The image is cut out by quadratic binomial equations expressing that a matrix of products has rank one, so the Segre map provides both a geometric and a coordinate-algebra description of products.

## Definitions and hypotheses

Let $k$ be a field and consider $\mathbb{P}^m_k\times\mathbb{P}^n_k$. Give the product the topology and structure inherited from the two projective factors. Define the Segre map on representatives by
$$\sigma:\mathbb{P}^m_k\times\mathbb{P}^n_k\longrightarrow \mathbb{P}^{(m+1)(n+1)-1}_k,\qquad ([x_0:\dots:x_m],[y_0:\dots:y_n])\longmapsto [x_i y_j]_{0\le i\le m,\,0\le j\le n}.$$

**Definition.** Multiplying all $x_i$ by $\lambda\in k^\times$ or all $y_j$ by $\mu\in k^\times$ multiplies every product $x_i y_j$ by $\lambda\mu$, so the projective class is unchanged. The target coordinates are indexed by the $(m+1)(n+1)$ products $z_{ij}=x_i y_j$. The image is the Segre variety $\Sigma_{m,n}$.

## Theorem and proof

**Theorem.** The Segre map $\sigma$ is a closed embedding of varieties. Its image is the set of projective points whose matrix $(z_{ij})$ has rank at most one, equivalently it is cut out by all $2\times2$ minors $z_{ij}z_{kl}-z_{il}z_{kj}=0$. The dimension of $\Sigma_{m,n}$ is $m+n$, and its degree with respect to the Segre line bundle is the binomial coefficient $\binom{m+n}{m}$.

**Proof sketch.** Injectivity follows because a nonzero rank-one matrix $z_{ij}=x_iy_j$ determines the projective vector $x$ up to scale from any nonzero row or column and then determines $y$. Conversely if a nonzero matrix $Z=(z_{ij})$ has rank one, choose an entry $z_{i_0j_0}\neq0$. Define $x_i=z_{ij_0}$ and $y_j=z_{i_0j}/z_{i_0j_0}$; the vanishing of all $2\times2$ minors gives $z_{ij}z_{i_0j_0}=z_{ij_0}z_{i_0j}$, hence $z_{ij}=x_i y_j$ and the matrix is recovered. The minors vanish identically on products and represent the inverse morphism on the open chart where a chosen product does not vanish. The dimension is additive because the Segre map is an embedding of the product, whose dimension is $m+n$. This derivation identifies the image with rank-one matrices and shows why the equations are quadrics.

The closedness follows because the minors define a projective closed set and the chartwise inversion gives a regular inverse map, so the product is isomorphic to its image.

## Worked example and failure modes

**Worked example.** For $m=n=1$ the Segre map sends $([x_0:x_1],[y_0:y_1])$ to $[x_0y_0:x_0y_1:x_1y_0:x_1y_1]\in\mathbb{P}^3_k$. Its image satisfies the single $2\times2$ minor equation
$$z_{00}z_{11}-z_{01}z_{10}=0,$$
a smooth quadric surface in $\mathbb{P}^3_k$. Over $\mathbb{F}_2$ the product $\mathbb{P}^1(\mathbb{F}_2)\times\mathbb{P}^1(\mathbb{F}_2)$ has $3\cdot3=9$ points, and the quadric has 9 points, matching the embedding.

**Counterexample.** The Segre image is not all of the target projective space. The point $[1:0:0:1]$ lies outside the quadric because the $2\times2$ determinant is $1\cdot1-0=1\neq0$. Its matrix has rank two and cannot be written as a product of two coordinate vectors. Hence the Segre embedding is a proper closed subvariety of the target rather than a surjection.

**Common mistake.** A student may think the target of the Segre embedding has dimension $(m+1)(n+1)-1$ and conclude that the product has that same dimension. The ambient projective space has that dimension, while the image has dimension $m+n$. For $\mathbb{P}^1\times\mathbb{P}^1$ the target is $\mathbb{P}^3$ dimension three, but the Segre quadric has dimension two.

## Related concepts

This lesson builds on projective space, homogeneous coordinate rings and products of varieties. It prepares tensor products of graded rings, multigraded geometry and the Veronese and quadric constructions.
