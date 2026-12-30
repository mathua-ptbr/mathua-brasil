# Extreme points and faces

Extreme points are the building blocks of convex sets and faces are the supporting pieces through them. In polytopes and products these notions become combinatorial, and counting faces, edges and vertices is a concrete way to test whether a point is extreme.

## Extreme points and faces of convex sets

Let $K$ be a convex subset of a real vector space. A point $x\in K$ is extreme when $x=ty+(1-t)z$ with $y,z\in K$ and $0<t<1$ implies $y=z=x$. A subset $F\subseteq K$ is a **face** when for all $y,z\in K$ and all $0<t<1$, the condition $ty+(1-t)z\in F$ implies $y,z\in F$. Every extreme point is a zero-dimensional face, and the empty set and $K$ itself are faces by convention. A face $F$ is **proper** when $F\ne K$. An exposing hyperplane $H=\{x:f(x)=\alpha\}$ with $f\le\alpha$ on $K$ defines a face $F=K\cap H$; in finite-dimensional polytopes every face is exposed, while in general locally convex spaces faces need not be exposed. The condition defining a face quantifies over all $y,z\in K$ and all interior convex weights, so checking only one direction is insufficient.

## Faces of polytopes and incidence counts

The $n$-dimensional cube $[0,a]^n$ has $2^n$ vertices and every vertex has $n$ incident edges, so its number of edges is $n2^{n-1}$. For $n=3$ and $a=1$ this gives $3\cdot4=12$ edges; for $n=8$ and $a=4$ it gives $8\cdot128=1024$. A face obtained by fixing $k$ of the $n$ coordinates to chosen boundary values leaves $n-k$ free coordinates, so its dimension is $n-k$; for $n=14$ and $k=7$ the face has dimension 7. These formulas follow by counting coordinates: a vertex fixes all $n$ coordinates, an edge leaves one free coordinate, and a $d$-dimensional face fixes $n-d$ coordinates. The side length $a>0$ affects metric quantities such as edge length, not the combinatorics of faces.

## Theorem

If $K\subseteq V$ and $L\subseteq W$ are compact convex sets, then $\operatorname{ext}(K\times L)=\operatorname{ext}(K)\times\operatorname{ext}(L)$.

## Products of convex sets and their vertices

### Proof sketch

**Proof sketch:** if $(x,y)$ is written as a nontrivial convex combination of two points in $K\times L$, then both coordinates are convex combinations in $K$ and $L$. If one coordinate is not extreme, the corresponding coordinate of $(x,y)$ has a nontrivial splitting, and if both coordinates are extreme the two convex combinations must be constant. Thus the extreme points of a product are exactly the pairs of extreme points.

## Worked example

For the product of the $\ell^1$ unit ball in $\mathbb{R}^m$, which has $2m$ extreme points, with the interval $[0,a]$, which has 2 endpoints, the product has $4m$ extreme points. For $m=12$ and $a=5$ this gives 48 extreme points.

## Counterexample

In the square $K=[-1,1]^2$ the point $(1/2,0)$ lies on the bottom edge and on the boundary of $K$, yet it is not extreme. Indeed $(1/2,0)=\tfrac12(0,0)+\tfrac12(1,0)$ is a nontrivial convex combination of two distinct points of $K$. This refutes the claim that every boundary point of a convex set is extreme. Only the four corners $(\pm1,\pm1)$ are extreme.

### Common mistake

Equating boundary points with extreme points, or defining a face by only requiring that its own points split inside $F$ instead of requiring all splitting points in $K$ to lie in $F$. The quantifier over $y,z\in K$ is essential and excludes midpoints of edges and interior points.

## Related concepts

This lesson builds on Krein-Milman and convex hulls. It prepares simplex methods, linear programming and the geometry of convex compact sets in locally convex spaces.
