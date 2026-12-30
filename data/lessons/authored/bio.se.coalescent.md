# Kingman coalescent and expected time to common ancestor

Looking backward in time, the genealogy of a sample of gene copies in a Wright-Fisher population is described by the Kingman coalescent. Each pair of lineages merges at rate $1/(2N)$ per generation, independently of others. From this simple stochastic process one computes the waiting time to the first merger, the expected time to the most recent common ancestor and the total branch length of the genealogy.

## Model assumptions

Consider a haploid or diploid neutral population with effective size $N$ and discrete non-overlapping generations under Wright-Fisher sampling. In the standard diploid coalescent a given pair of lineages coalesces with probability $1/(2N)$ per generation, so its waiting time is geometric with mean $2N$ generations. For $k$ lineages there are $\binom{k}{2}$ pairs, giving total coalescence rate $\binom{k}{2}/(2N)$ per generation. In the continuous-time approximation with $N$ large, waiting times are exponential with mean $2N/\binom{k}{2}=\frac{4N}{k(k-1)}$ generations. Mutation is superimposed later on the genealogy; the coalescent itself is neutral with constant population size and no recombination.

## Kingman coalescent and pair coalescence

Trace $k$ lineages backward one generation at a time. Each lineage chooses a parent uniformly among $2N$ gene copies. Two lineages coalesce if they choose the same parent, which occurs with probability $1/(2N)$ for a specified pair. There are $\binom{k}{2}=k(k-1)/2$ pairs, so for small $k$ relative to $2N$ the probability that some pair coalesces in one generation is approximately $\binom{k}{2}/(2N)$ and multiple coalescences are negligible. The waiting time to go from $k$ lineages to $k-1$ is therefore approximately exponential with mean $T_k=\frac{2N}{\binom{k}{2}}=\frac{4N}{k(k-1)}$ generations. In coalescent time units of $2N$ generations this is $2/[k(k-1)]$. For $k=2$ the mean wait is $4N/(2\cdot 1)=2N$ generations.

## Derivation

### Expected time to most recent common ancestor

The time to the most recent common ancestor (TMRCA) of $n$ lineages is the sum of waiting times from $k=n$ down to $k=2$: $T_{MRCA}=\sum_{k=2}^{n}T_k=\sum_{k=2}^{n}\frac{4N}{k(k-1)}$. Use partial fractions $\frac{1}{k(k-1)}=\frac{1}{k-1}-\frac{1}{k}$ so the sum telescopes: $\sum_{k=2}^{n}\left(\frac{1}{k-1}-\frac{1}{k}\right)=1-\frac{1}{n}=\frac{n-1}{n}$. Therefore $E[T_{MRCA}]=4N\left(1-\frac{1}{n}\right)$ generations. For $n=2$ this is $2N$, for $n=3$ it is $8N/3$ and as $n\to\infty$ it approaches $4N$. Adding more lineages has diminishing returns because most coalescent time is spent waiting for the last few lineages to merge.

## Total branch length and diversity

The total branch length of the coalescent tree is obtained by weighting each waiting interval with $k$ branches. During the interval with $k$ lineages, which lasts on average $T_k=4N/[k(k-1)]$ generations, there are $k$ branches, contributing $k\cdot 4N/[k(k-1)]=4N/(k-1)$ branch-generations. Summing $k=2$ to $n$ gives $L_{tot}=4N\sum_{j=1}^{n-1}\frac{1}{j}=4N H_{n-1}$ where $H_{n-1}$ is the harmonic number. In a neutral infinite-sites model, mutations occur along branches at rate $\mu$ per site per generation or scaled rate $\theta=4N\mu$, so the expected number of segregating sites is proportional to total branch length. Pairwise nucleotide diversity equals the expected pairwise coalescence time times mutation rate; for a pair this is $2N$ generations giving $\pi=4N\mu$ per site under the standard diploid convention.

## Worked example

Take $N=1000$ and a sample of $n=5$ lineages. The expected time to first coalescence is $T_5=4N/[5\cdot 4]=4000/20=200$ generations. The expected TMRCA is $4N(1-1/5)=4000\cdot 0.8=3200$ generations. The harmonic number for $n-1=4$ is $H_4=1+1/2+1/3+1/4=2.08333$, so the expected total branch length is $4\cdot 1000\cdot 2.08333\approx 8333.33$ branch-generations. For comparison, for $n=2$ the total branch length is $4N H_1=4000$ branch-generations, while TMRCA is 2000 generations because two branches coexist for 2000 generations on average.

## Counterexample and limitations

The Kingman coalescent assumes a panmictic Wright-Fisher population of constant size and neglects selection and population structure. If population size changes over time, coalescence rates change and the simple 4N formulas fail; growing populations produce genealogies with many old lineages and long external branches. Recombination makes different loci have different genealogies. Selection distorts genealogies near selected sites. Finally, the continuous-time coalescent is an approximation that assumes $n\ll 2N$ and no multiple mergers in one generation, which fails for samples of size comparable to population size or for sweepstakes reproductive success.

### Common mistake

Students often write TMRCA for $n$ lineages as $2N(1-1/n)$ instead of $4N(1-1/n)$ or forget the factor of two between haploid $N$ and diploid $2N$ conventions. Another mistake is to state that total branch length equals TMRCA; total branch length counts all $k$ lineages simultaneously and grows faster, reaching $4N H_{n-1}$. Finally, they may think adding more samples always increases TMRCA substantially; the expected TMRCA increases from $2N$ for two lineages to at most $4N$, saturating quickly.

## Related concepts

This lesson builds on Wright-Fisher drift and Markov chains. It connects to molecular evolution, phylogenetics and tests of natural selection.
