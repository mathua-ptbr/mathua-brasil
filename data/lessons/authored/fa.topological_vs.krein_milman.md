# Krein-Milman theorem

The Krein-Milman theorem says that a compact convex set in a Hausdorff locally convex space is the closed convex hull of its extreme points. It lets one reduce optimization over a large convex set to optimization over its extreme points and is the structural reason simplex and ball examples have finite vertex descriptions.

## Extreme points and the Krein-Milman theorem

A point $x$ of a convex set $K$ is **extreme** when $x=ty+(1-t)z$ with $y,z\in K$ and $0<t<1$ forces $y=z=x$. Let $K$ be a nonempty compact convex subset of a Hausdorff locally convex topological vector space $X$.

## Theorem

Then $K$ equals the closed convex hull of its extreme point set $\operatorname{ext}(K)$: $K=\overline{\operatorname{conv}}(\operatorname{ext}(K))$. In particular $\operatorname{ext}(K)\ne\varnothing$. The compactness, convexity, nonemptiness and local convex Hausdorff hypotheses are all used.

### Proof sketch

The proof uses Zorn's lemma on the family of compact convex subsets of $K$ ordered by reverse inclusion and a separation argument to show a minimal element is a singleton, which must be an extreme point.

## Closed convex hulls of extreme points

The equality in Krein-Milman is a closed convex hull statement: every $x\in K$ is a weak or norm limit of finite convex combinations of extreme points when the space is locally convex. One cannot replace the closed convex hull by the algebraic convex hull in infinite dimensions. In finite dimensions Caratheodory reduces the number of points needed to at most $\dim X+1$, while in infinite dimensions a point can require an infinite limiting process even when the set is compact.

## Worked example

For the unit ball of $\ell^1_n$ the extreme points are precisely the coordinate vectors $\pm e_i$, and there are $2n$ of them: for $n=16$ there are 32, and for a ball of positive radius $r$ the extreme points are $\pm r e_i$ with the same count. The closed convex hull of these $2n$ points is the cross-polytope $\{|x_1|+\cdots+|x_n|\le r\}$.

## Extreme points of l1 balls, simplices and segments

For the scaled standard simplex $S=\{x\in\mathbb{R}^n:x_i\ge0,\ \sum x_i\le r\}$ with $r>0$, the extreme points are 0 and $r e_1,\dots,r e_n$, giving $n+1$ vertices; for $n=35$ and $r=4$ there are 36 extreme points. On a segment between two points $P=(nA,0)$ and $Q=(0,nB)$ the extreme points are the two endpoints. A convex combination with barycentric weight $k/n$ on $P$ and $(n-k)/n$ on $Q$ is the point $(kA,(n-k)B)$. For $n=5$, $k=2$, $A=3$ and $B=4$ the point is $(6,12)$ and the sum of its coordinates is $6+12=18$. Every such point lies in the closed convex hull of the two endpoints, as the theorem predicts.

## Counterexample

The open interval $K=(0,1)$ in $\mathbb{R}$ is convex and nonempty but not compact, and it has no extreme points at all: for any $x\in(0,1)$ choose $t\in(0,1)$ small enough that $x-t$ and $x+t$ remain in $(0,1)$, then $x$ is the midpoint of those two distinct points. This shows why compactness or closedness cannot be dropped from Krein-Milman. The closed interval $[0,1]$ restores compactness and its extreme points are 0 and 1.

### Common mistake

Assuming that Krein-Milman gives every point of an infinite-dimensional compact convex set as a finite convex combination of extreme points, or forgetting to check that the set is compact and convex. The theorem gives the closed convex hull, and in infinite dimensions the closure is essential.

## Related concepts

This lesson builds on Banach-Alaoglu and the basic theory of topological spaces. It prepares Extreme points and faces, Choquet theory and optimization over compact convex sets.
