# Universal source coding and minimax redundancy

A universal code compresses data from a family of sources without knowing which member produced the data. Its performance is judged by redundancy over the best code for the true source, and by the minimax redundancy over the whole family.

## Universal codes and minimax redundancy

Let $\mathcal P$ be a class of probability laws on finite strings of length $n$ and let a code assign probability $q(x^n)$ to each string. For a true law $p_\theta$ the redundancy is
$$R_n(\theta)=D(p_\theta\Vert q)=\mathbb E_{p_\theta}\left[\log_2\frac{p_\theta(X^n)}{q(X^n)}\right],$$
which is the expected excess code length. The minimax redundancy is $\inf_q\sup_{\theta} R_n(\theta)$. A universal code for an infinite family achieves redundancy growing sublinearly in $n$ relative to the family description length, and for finite parameter families typically grows like $(d/2)\log_2 n$.

## Krichevsky-Trofimov mixture for binary sources

The Krichevsky-Trofimov estimator uses the Beta$(1/2,1/2)$ mixture over the unknown Bernoulli parameter $\theta$. For a binary string of length $n$ with $k$ ones its assigned probability is
$$P_{KT}(x^n)=\frac{\prod_{i=0}^{k-1}(i+1/2)\prod_{j=0}^{n-k-1}(j+1/2)}{n!}.$$
The sequential predictive probability for a one after $k$ ones and $n-k$ zeros is $(k+1/2)/(n+1)$. The induced redundancy over Bernoulli laws satisfies $R_n\le \tfrac12\log_2 n+1$ bits for all parameters, which stays finite per symbol as $n\to\infty$.

## Enumerative coding and type classes

For a binary string of length $n$ with exactly $k$ ones the type class has $\binom{n}{k}$ strings. An enumerative code can index the string within its type class using $\lceil\log_2\binom{n}{k}\rceil$ bits. The type parameter $k$ itself needs about $\tfrac12\log_2 n$ bits, so a two-stage enumerative universal code pays a logarithmic overhead per block that vanishes per symbol. The exponent is the binary entropy $h_2(k/n)$ times $n$ up to logarithmic terms.

## Derivation

For a binary string with $k$ ones the Krichevsky-Trofimov mixture assigns probability
$$P_{KT}(x^n)=\frac{\prod_{i=0}^{k-1}(i+1/2)\prod_{j=0}^{n-k-1}(j+1/2)}{n!},$$
which is the Beta$(1/2,1/2)$ integral of $\theta^k(1-\theta)^{n-k}$. Comparing this with the maximum-likelihood Bernoulli probability $(k/n)^k(1-k/n)^{n-k}$ and applying Stirling's bounds yields the redundancy bound $R_n\le\tfrac12\log_2 n+1$ bits. Within a type class of $\binom{n}{k}$ strings, enumerative coding uses $\lceil\log_2\binom{n}{k}\rceil$ bits and describing $k$ adds about $\tfrac12\log_2 n$ bits.

## Worked example

Take a binary block of length $n=4$ with $k=1$ one. The type class has $\binom41=4$ strings, so an enumerative index uses $\log_2 4=2$ bits. The KT probability of any specific such string is
$$P_{KT}=\frac{(1/2)(1/2)(3/2)(5/2)}{4!}=\frac{15/16}{24}=\frac{5}{128}.$$
Its ideal code length is $-\log_2(5/128)=\log_2(128/5)=4.678072$ bits. The corresponding KT upper bound for block length $n=4$ is $\tfrac12\log_2 4+1=2$ bits for the redundancy, and the difference between the length and the entropy of the type is consistent with that bound.

## Counterexample

No code can have zero redundancy for every distribution in a nontrivial class. With a single binary code on strings of length $n$, probability mass must sum to one over $2^n$ strings. A code optimized for a fair coin assigns total expected length near $n$ bits; on a highly biased source whose entropy is near zero the same code pays close to $n$ bits and has redundancy approaching $n$. Minimax redundancy is necessarily positive and grows at least logarithmically with $n$ for a continuum of parameters.

### Common mistake

A common mistake is to confuse KT probability with the true maximum-likelihood probability $\hat\theta^k(1-\hat\theta)^{n-k}$ or to forget that universal coding pays for describing the type. Another error is to expect Lempel-Ziv or arithmetic coding with a naive fixed model to achieve zero redundancy on every source.

## Related concepts

This lesson builds on KL divergence, Gibbs' inequality and Lempel-Ziv coding and feeds into the method of types and Sanov's theorem.
