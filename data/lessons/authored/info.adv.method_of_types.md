# Method of types and empirical distributions

The method of types groups sequences by their empirical symbol frequencies. Although each type class has exponential size, there are only polynomially many types, which turns probability calculations into optimization over empirical distributions.

## Types and type classes

For a sequence $x^n=(x_1,\dots,x_n)$ over an alphabet $\mathcal X$ the type $P_{x^n}$ is the empirical distribution $P_{x^n}(a)=\frac1n N(a\mid x^n)$ where $N(a\mid x^n)$ counts occurrences of $a$. The type class $T(P)$ is the set of all sequences with empirical distribution $P$. For a type with counts $n_a=nP(a)$ the multinomial count formula gives
$$|T(P)|=\frac{n!}{\prod_{a\in\mathcal X} n_a!}.$$
For a binary alphabet with $nP(1)=k$ this is the binomial coefficient $\binom nk$. All sequences in the same type class share the empirical entropy $H(P)$.

## Number of types and size of type classes

The number of distinct types of length $n$ over an alphabet of size $m$ equals the number of weak compositions of $n$ into $m$ parts:
$$\left|\mathcal P_n\right|=\binom{n+m-1}{m-1}\le (n+1)^m.$$
This count grows polynomially in $n$ while the total number of sequences $m^n$ grows exponentially. The size of a type class satisfies the exponential bounds
$$(n+1)^{-m}2^{nH(P)}\le |T(P)|\le 2^{nH(P)}$$
up to the exact multinomial formula. The polynomial factor is negligible in the exponent for large $n$.

## Probability of a type class

Under an i.i.d. source $Q$ the probability of a sequence $x^n$ depends only on its type: $Q^n(x^n)=\prod_a Q(a)^{nP(a)}$. Therefore the probability of the entire type class is
$$Q^n(T(P))=|T(P)|\,2^{-n\left(H(P)+D(P\Vert Q)\right)}$$
which is of order $2^{-nD(P\Vert Q)}$ up to the same polynomial factor. Maximizing probability over types corresponds to minimizing $D(P\Vert Q)$ over the allowed set of empirical distributions, which is exactly the optimization in Sanov's theorem.

## Derivation

For a type $P$ with counts $n_a=nP(a)$ the multinomial count gives $|T(P)|=n!/\prod_a n_a!$, while the number of types satisfies $|\mathcal P_n|=\binom{n+m-1}{m-1}\le (n+1)^m$. Stirling bounds yield $(n+1)^{-m}2^{nH(P)}\le |T(P)|\le 2^{nH(P)}$. Under an iid source $Q$ each sequence of type $P$ has probability $2^{-n(H(P)+D(P\Vert Q))}$, so multiplying by the class size gives $Q^n(T(P))$ of order $2^{-nD(P\Vert Q)}$ up to the polynomial factor.

## Worked example

Take binary sequences of length $n=8$ with $k=2$ ones. The type class has size
$$\binom82=\frac{8!}{2!\,6!}=28.$$
Under a fair coin the probability of this type class is $28/2^8=28/256=0.109375$. The number of distinct binary types of length 8 is $n+1=9$, matching the general formula $\binom{n+2-1}{2-1}=\binom91=9$. For a ternary alphabet with $n=5$ the number of types is $\binom{5+3-1}{3-1}=\binom72=21$. The exponential entropy term for the binary type is $2^{n h_2(1/4)}=2^{8\cdot0.811278}=2^{6.490225}\approx 89.9$, which overestimates the true type-class size 28 by a polynomial factor.

## Counterexample

The exponential relation $|T(P)|=2^{nH(P)}$ is not exact. At $n=8$ and $k=2$ the exact binomial size is 28 while $2^{n h_2(1/4)}\approx 89.9$, a factor of about 3.2. The discrepancy comes from the factorial polynomial prefactor. Treating the size as exactly $2^{nH(P)}$ gives wrong finite-length counts even though it is correct in the exponent as $n\to\infty$.

### Common mistake

A common mistake is to confuse the number of types with the number of sequences or to omit the multinomial coefficient when summing type-class probabilities. Another error is to use the type-class exponent $2^{nH(P)}$ to compute exact probabilities at small $n$ without the polynomial prefix factor.

## Related concepts

This lesson builds on combinatorics and typical sets and leads to Sanov's theorem, universal coding and universal hypothesis testing.
