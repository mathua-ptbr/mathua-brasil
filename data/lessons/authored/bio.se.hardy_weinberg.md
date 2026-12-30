# Hardy-Weinberg diploid genotype equilibrium

In a large randomly mating diploid population with no evolutionary forces, allele frequencies stay constant and genotype frequencies settle after one generation to the square of allele frequencies. The Hardy-Weinberg principle is the null model of population genetics: departures from its predicted genotype proportions signal selection, drift, nonrandom mating, mutation or migration.

## Model assumptions

Consider a single autosomal locus with two alleles $A$ and $a$ in a diploid population. Let $p$ be the frequency of $A$ and $q=1-p$ the frequency of $a$. Assumptions are random mating, infinite population size with no genetic drift, no selection, no mutation, no migration and Mendelian segregation in both sexes with equal allele frequencies. Under these assumptions the genotype frequencies are $P(AA)=p^2$, $P(Aa)=2pq$ and $P(aa)=q^2$ in the next generation. The proportions sum to $(p+q)^2=1$.

## Derivation

### Hardy-Weinberg assumptions and genotype frequencies

With random mating gametes carrying $A$ and $a$ combine independently to form zygotes. The probability of an $A$ egg meeting an $A$ sperm is $p^2$, giving $AA$ frequency $p^2$. The probability of $Aa$ is the sum of $A$ egg with $a$ sperm and $a$ egg with $A$ sperm, which is $p q+p q=2pq$. The $aa$ frequency is $q^2$. Because $p+q=1$, the three frequencies sum to $p^2+2pq+q^2=1$. The allele frequency in the next generation is $p'=p^2+\frac{1}{2}(2pq)=p^2+pq=p(p+q)=p$, so allele frequencies are unchanged by random mating alone. Genotype proportions reach Hardy-Weinberg equilibrium after one generation of random mating regardless of the previous genotype distribution, provided allele frequencies are the same in both sexes.

## Allele frequency from genotype counts

From observed numbers $n_{AA}$, $n_{Aa}$, $n_{aa}$ in a sample of $N=n_{AA}+n_{Aa}+n_{aa}$ diploid individuals, each $AA$ carries two $A$ alleles, each $Aa$ carries one $A$ allele and each $aa$ carries none. The total number of gene copies is $2N$. Therefore the estimated allele frequency is $p=\frac{2n_{AA}+n_{Aa}}{2(n_{AA}+n_{Aa}+n_{aa})}$ and $q=1-p=\frac{2n_{aa}+n_{Aa}}{2N}$. As a percentage this is $100p$. The heterozygote count enters once rather than twice because a heterozygote carries one copy of each allele. This counting estimator is exact for the sample allele frequency and makes no Hardy-Weinberg assumption, though the expected genotype proportions under Hardy-Weinberg follow only if the equilibrium assumptions hold.

## Expected genotype counts

Under Hardy-Weinberg equilibrium with allele frequency $p$, the expected number of $AA$ homozygotes in a sample of $N$ individuals is $Np^2$, expected $Aa$ is $2Np(1-p)$ and expected $aa$ is $N(1-p)^2$. For example if $p$ is given per thousand as $p_{\text{permille}}$, then $p=p_{\text{permille}}/1000$ and expected $AA$ count is $N(p_{\text{permille}}/1000)^2$. Expected heterozygote percentage is $100\cdot 2p(1-p)$, which is maximized at $p=0.5$ where it equals 50 percent. Expected heterozygosity decreases toward zero as an allele approaches fixation, because one allele becomes rare and most individuals are homozygotes. Observed counts can be compared with these expectations using goodness-of-fit or exact tests to detect departures from random mating.

## Worked example

Take a sample of $N=200$ diploid individuals with $n_{AA}=60$, $n_{Aa}=100$ and $n_{aa}=40$. The allele frequency of $A$ is $p=(2\cdot 60+100)/(2\cdot 200)=220/400=0.55$, and $q=0.45$. Under Hardy-Weinberg equilibrium the expected heterozygote percentage is $2(0.55)(0.45)\cdot 100=49.5$ percent, while the observed heterozygote percentage is $100/200=50$ percent. The expected $AA$ count is $200(0.55)^2=200\cdot 0.3025=60.5$ and the expected $aa$ count is $200(0.45)^2=200\cdot 0.2025=40.5$, very close to the observed counts.

## Counterexample and limitations

Hardy-Weinberg proportions do not imply that no evolution is occurring if allele frequencies are constant at one locus but genotype frequencies deviate from $p^2,2pq,q^2$. Such deviations can be caused by inbreeding, assortative mating, selection acting before sampling or population admixture (Wahlund effect). Small populations violate the infinite-size assumption and drift changes allele frequencies randomly each generation. If allele frequencies differ between males and females, the population reaches Hardy-Weinberg proportions only after two generations of random mating, not one. Finally, the allele-counting formula is always valid for the sample, but the expected genotype formula is a model prediction, not an identity.

### Common mistake

Students often confuse allele frequency $p$ with genotype frequency and write $AA=p$ instead of $p^2$. Another mistake is to double-count heterozygotes when computing $p$ from counts, using $2n_{Aa}$ instead of $n_{Aa}$. When computing heterozygote percentage from $p$, they may forget the factor of 2 or the factor of 100, reporting $p(1-p)$ as a percent when it is the genotype fraction without the factor two. Finally, they may think Hardy-Weinberg equilibrium requires genotype frequencies to be exactly the same in parents and offspring from an arbitrary non-equilibrium start; in fact one generation of random mating suffices when allele frequencies are equal in both sexes.

## Related concepts

This lesson builds on compound probability. It leads to natural selection, Wright-Fisher drift, mutation-selection balance and coalescent theory.
