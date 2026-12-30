# Projective subspaces and incidence

Projective subspaces are the images of linear subspaces of the ambient vector space. Their dimension is one less than the vector-space dimension, a shift that causes intersection invariants to behave differently from affine linear algebra. Incidence between projective subspaces is governed by dimension counting, and over finite fields projective subspaces provide exact point counts and concrete checks of incidence inequalities.

## Definitions and hypotheses

Let $k$ be a field and let $W\subset k^{n+1}$ be a nonzero linear subspace of dimension $r+1$. The projective subspace associated with $W$ is
$$\mathbb{P}(W)=\{[x]:x\in W\setminus\{0\}\}\subset\mathbb{P}^n_k,$$
and it has projective dimension $r$. Equivalently a projective subspace is the common zero locus in $\mathbb{P}^n_k$ of a finite list of homogeneous linear forms of rank $n-r$.

**Definition.** The codimension of $\mathbb{P}(W)$ in $\mathbb{P}^n_k$ is $n-r$. The hyperplane is the case $r=n-1$. Two projective subspaces are incident when their intersection is nonempty. A point $[x]$ lies in $\mathbb{P}(W)$ precisely when the homogeneous vector $x$ lies in $W$.

## Theorem and proof

**Theorem.** Let $L_1=\mathbb{P}(W_1)$ and $L_2=\mathbb{P}(W_2)$ be projective subspaces of $\mathbb{P}^n_k$ with dimensions $r$ and $s$. If their intersection is nonempty then
$$\dim(L_1\cap L_2)\ge r+s-n.$$
In particular any two projective lines in $\mathbb{P}^2_k$ meet, while in $\mathbb{P}^3_k$ lines may be disjoint. Over $\mathbb{F}_q$ a projective subspace of dimension $r$ has $(q^{r+1}-1)/(q-1)=1+q+\dots+q^r$ points.

**Proof sketch.** The intersection $\mathbb{P}(W_1)\cap\mathbb{P}(W_2)=\mathbb{P}(W_1\cap W_2)$ when $W_1\cap W_2\neq\{0\}$. By the dimension formula for vector subspaces,
$$\dim(W_1\cap W_2)=\dim W_1+\dim W_2-\dim(W_1+W_2)\ge (r+1)+(s+1)-(n+1)=r+s+1-n.$$
Subtracting one for projectivization gives $\dim\mathbb{P}(W_1\cap W_2)\ge r+s-n$. When $r=s=1$ and $n=2$ the lower bound is 0, so the intersection cannot be empty. The finite-field point count repeats the vector-space count from projective space inside dimension $r$. This derivation shows the extra plus one that distinguishes projective incidence from affine incidence of vector subspaces.

## Worked example and failure modes

**Worked example.** In $\mathbb{P}^2_k$ the two lines $L_1=V(x_0)$ and $L_2=V(x_1)$ are defined by homogeneous linear equations of rank one each. Their intersection requires $x_0=x_1=0$, so it is the single point $[0:0:1]$ of dimension 0. Over $\mathbb{F}_3$ the line $L_1=V(x_0)$ has projective dimension 1, hence $(3^2-1)/(3-1)=4$ points, namely $[0:1:0],[0:0:1],[0:1:1],[0:1:2]$.

**Counterexample.** The claim that any two projective subspaces of positive dimension meet fails in $\mathbb{P}^3_k$. Let $L_1=V(x_0,x_1)$ and $L_2=V(x_2,x_3)$. A point in the intersection would have all four coordinates zero, which is not a projective point, so $L_1\cap L_2=\emptyset$. Here the dimension inequality gives $1+1-3=-1$, which permits emptiness and does not require a point.

**Common mistake.** A student may count the equations cutting out a projective subspace without the dimension shift and conclude that $r$ independent homogeneous linear forms cut out dimension $n-r+1$. In fact $n+1$ homogeneous variables, $r$ independent linear conditions leave vector dimension $n+1-r$ and projective dimension $n-r$. For a single hyperplane in $\mathbb{P}^2$ the answer is $2-1=1$, a projective line, not dimension two.

## Related concepts

This lesson builds on projective space and linear varieties. It leads to Bezout incidence, linear systems and the geometry of hyperplane sections of projective varieties.
