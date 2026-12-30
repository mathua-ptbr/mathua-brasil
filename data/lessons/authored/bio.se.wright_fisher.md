# Wright-Fisher genetic drift and fixation probability

In a finite population, random sampling of gametes causes allele frequencies to fluctuate even without selection. The Wright-Fisher model idealizes this drift by drawing the next generation from a binomial distribution. Drift reduces genetic diversity over time and eventually fixes one allele or the other; the probability that a neutral allele fixes equals its current frequency.

## Model assumptions

Consider a diploid population with $N$ individuals and two neutral alleles with $2N$ gene copies. In each non-overlapping generation, $2N$ gene copies are drawn independently with replacement from the current allele pool. If the current allele frequency is $p$, the number of copies of allele $A$ in the next generation is $X\sim\operatorname{Binomial}(2N,p)$ and $p'=X/(2N)$. Assumptions are no selection, no mutation, no migration, random mating, constant population size and no overlapping generations. The diffusion approximation replaces discrete generations by a continuous-time limit when $N$ is large.

## Wright-Fisher sampling model

Given the current frequency $p$, the next generation count has mean $E[X]=2Np$ and variance $\operatorname{Var}(X)=2Np(1-p)$. Therefore the allele frequency $p'=X/(2N)$ has $E[p']=p$, so allele frequency is a martingale and drift is unbiased in expectation, while $\operatorname{Var}(p')=\frac{p(1-p)}{2N}$. The process has absorbing boundaries $p=0$ and $p=1$ because once an allele is lost or fixed no further variation is generated without mutation. Conditional on $p$, the next generation sampling is independent of previous generations. For large $2N$, typical frequency fluctuations per generation are of order $\sqrt{p(1-p)/(2N)}$, small for large populations and large for small ones.

## Derivation

### Neutral fixation probability

Let $u(p)$ be the probability that an allele at frequency $p$ eventually fixes at $p=1$. Since $p$ is a martingale and the absorbing states are 0 and 1, the optional stopping theorem gives $p=E[p_\infty]=1\cdot u(p)+0\cdot(1-u(p))=u(p)$. Therefore the neutral fixation probability equals the initial frequency $p$. If an allele is present in $i$ of $2N$ gene copies, its fixation probability is $i/(2N)$. Symmetrically its probability of eventual loss is $1-i/(2N)$. For a new neutral mutation present in one copy, the fixation probability is $1/(2N)$, tiny in large populations. Selection changes this by weighting reproductive success; under neutrality every copy has equal expected contribution.

## Heterozygosity decay and drift variance

Let $H_t$ be the probability that two randomly chosen gene copies in generation $t$ differ or the expected heterozygosity. Under neutral Wright-Fisher sampling, with probability $1/(2N)$ two lineages choose the same parental copy and coalesce, so they are identical by descent; otherwise they choose distinct parents and retain diversity. This gives $H_{t+1}=H_t\left(1-\frac{1}{2N}\right)$ and after $t$ generations $H_t=H_0\left(1-\frac{1}{2N}\right)^t$. Heterozygosity decays approximately exponentially as $H_0e^{-t/(2N)}$ for large $N$, with effective population size controlling the rate. The allele frequency variance after one generation is $\operatorname{Var}(p')=\frac{p(1-p)}{2N}$, which is the per-generation diffusion coefficient of the WF process.

## Worked example

Take a diploid population of $N=50$, so $2N=100$ gene copies. If an allele is present in $i=20$ copies, its frequency is $p=0.2$ and its neutral fixation probability is $i/(2N)=20/100=0.2$, or 20 percent. The one-generation variance of allele frequency at $p=0.2$ is $p(1-p)/(2N)=0.2\cdot 0.8/100=0.0016$, which equals 16 in units of $10^{-4}$. If initial heterozygosity is $H_0=0.4$, after $t=20$ generations $H_{20}=0.4(1-1/100)^{20}=0.4(0.99)^{20}\approx 0.4\cdot 0.8179=0.3272$, so about 32.72 percent heterozygosity remains.

## Counterexample and limitations

The simple Wright-Fisher model assumes constant $N$ and a single panmictic population; in reality population size fluctuates and the harmonic mean of $N$ determines the effective drift rate. It ignores selection, mutation and population structure, all of which modify fixation probabilities and heterozygosity. The binomial sampling assumes independent draws; in species with skewed reproductive success the effective population size $N_e$ is much smaller than census size, so drift is stronger than $N$ suggests. The discrete formula $H_t=H_0(1-1/(2N))^t$ is exact for the ideal WF process but becomes a poor approximation if $N$ is interpreted as census size rather than effective size. Finally, neutral fixation probability $p$ applies only to neutral alleles; a beneficial allele has higher fixation probability and a deleterious one lower.

### Common mistake

Students often say fixation probability of a new mutation is $1/N$ instead of $1/(2N)$, forgetting diploidy, or use the current count $i$ rather than frequency $i/(2N)$. Another mistake is to compute heterozygosity decay with factor $1-1/N$ instead of $1-1/(2N)$. Finally, they may think drift stops once an allele becomes rare; in the WF model drift continues and absorption occurs in finite expected time, though the expected time to fixation from $p$ is longer for intermediate frequencies.

## Related concepts

This lesson builds on Hardy-Weinberg equilibrium and Markov chains. It leads to the Kingman coalescent, molecular clocks and population genomics.
