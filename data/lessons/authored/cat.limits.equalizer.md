# Equalizers

An equalizer is the universal object on which two parallel morphisms become equal. In sets it is the subset where the two functions agree and in categories of algebraic structures it is often an equation-solving subobject. This lesson defines equalizers, gives finite modular examples, relates equalizers to monomorphisms and proves the universal property.

## Definition and notation

Let $f,g:X\to Y$ be parallel morphisms in a category $\mathcal{C}$. An **equalizer** of $f$ and $g$ is an object $E$ together with a morphism $e:E\to X$ such that $f\circ e=g\circ e$ and for every morphism $h:Z\to X$ with $f\circ h=g\circ h$ there is a unique morphism $u:Z\to E$ with $e\circ u=h$.

## Equalizers as solutions of equations

In the category of sets, the equalizer of $f,g:X\to Y$ is the subset $E=\{x\in X:f(x)=g(x)\}$ with the inclusion map. On the residues modulo $n$, define $f(x)=x$ and $g(x)=a x$. The equalizer consists of solutions to $(a-1)x\equiv0\pmod n$, whose number is $\gcd(a-1,n)$. For example with $n=12$ and $a=4$, the equalizer has $\gcd(3,12)=3$ elements, namely $x=0,4,8$.

## Equalizers are monomorphisms

The equalizer morphism $e:E\to X$ is always a monomorphism. If $e\circ u=e\circ v$, then $u$ and $v$ are both factorizations of the same cone through $E$ and uniqueness in the universal property gives $u=v$. In the category of finite sets, equalizer inclusions are monomorphisms and the number of monomorphisms from an $a$-element set to a $b$-element set is the falling factorial $b(b-1)\cdots(b-a+1)$.

## Equalizers modulo integers

A second modular family takes $f(x)=d x$ and $g(x)=0$ on $\mathbb{Z}/n\mathbb{Z}$. The equalizer is the set of solutions to $d x\equiv0\pmod n$, which again has $\gcd(d,n)$ elements. For $n=18$ and $d=4$, the count is $\gcd(4,18)=2$, the residues 0 and 9. The equalizer is the kernel of multiplication by $d$ when the category is abelian groups or modules.

## Theorem and proof sketch

**Theorem.** The equalizer $e:E\to X$ of $f,g:X\to Y$ is unique up to unique isomorphism and is a monomorphism. In a category with finite products, products and equalizers together suffice to construct all finite limits.

- Proof. Uniqueness: if $(E,e)$ and $(E',e')$ are equalizers, the universal property of $E$ applied to $e':E'\to X$ gives a unique $u:E'\to E$ with $e\circ u=e'$ and the property of $E'$ gives a unique $v:E\to E'$ with $e'\circ v=e$. Then $e\circ(u\circ v)=e$ and $e'\circ(v\circ u)=e'$ and uniqueness of factorizations through the equalizers gives $u\circ v=1_E$ and $v\circ u=1_{E'}$. For monicity, if $e\circ u=e\circ v:Z\to X$, then both $u$ and $v$ are morphisms into $E$ whose composite with $e$ equals the same $h$, so by uniqueness $u=v$.

## Worked example

On $\mathbb{Z}/12\mathbb{Z}$, let $f(x)=x$ and $g(x)=4x$. The equalizer consists of $x$ with $3x\equiv0\pmod{12}$, which are 0,4,8, so it has 3 elements. For $f(x)=6x$ and $g(x)=0$ on $\mathbb{Z}/15\mathbb{Z}$, the equalizer has $\gcd(6,15)=3$ elements. The equalizer inclusion is a monomorphism and the number of monomorphisms from a 2-element set to a 5-element set is $5\cdot4=20$.

## Counterexample and common mistake

Equalizers need not be epimorphisms. On the category of abelian groups, the equalizer of the identity map and the negation map on $\mathbb{Z}$ is the inclusion $\{0\}\to\mathbb{Z}$, which is not an epimorphism because the quotient map $\mathbb{Z}\to\mathbb{Z}/2\mathbb{Z}$ and the zero map $\mathbb{Z}\to\mathbb{Z}/2\mathbb{Z}$ agree on $\{0\}$ but differ on 1. Thus an equalizer can be a proper monomorphism with nontrivial cokernel.

### Common mistake

A common mistake is to confuse the equalizer of $f$ and $g$ with their intersection when $f$ and $g$ have different domains. Equalizers require a parallel pair with the same domain and codomain. When the maps are into different targets the analogous notion is a pullback after forming a common target.

## Related concepts

This lesson builds on universal properties and monomorphisms. It leads to coequalizers by duality, pullbacks, kernels in abelian categories and limits of general diagrams.
