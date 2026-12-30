# Haploid and diploid selection dynamics

Natural selection changes allele frequencies when genotypes differ in viability or fertility. In haploid organisms the response to selection is a direct reweighting by fitness. In diploid organisms dominance makes the dynamics richer: directional selection fixes an allele, overdominance maintains a stable polymorphism and underdominance creates an unstable threshold.

## Model assumptions

Consider a single locus with two alleles and constant genotype fitnesses, no mutation, no migration, no drift (infinite population) and non-overlapping generations. For haploids let alleles 1 and 2 have frequencies $p$ and $1-p$ before selection and fitnesses $w_1,w_2>0$; after selection $p'=\frac{pw_1}{pw_1+(1-p)w_2}$. For diploids let genotype fitnesses be $w_{AA}$, $w_{Aa}$ and $w_{aa}$ with random mating so genotype frequencies before selection are $p^2,2pq,q^2$. Fitness is viability from zygote to adult; selection is viability or fecundity acting before random mating in the next generation.

## Haploid selection dynamics

In haploids the frequency of allele 1 after selection is $p'=\frac{pw_1}{p w_1+(1-p)w_2}$, where the denominator $\bar w=pw_1+(1-p)w_2$ is mean fitness. The change in allele frequency is $\Delta p=p'-p=\frac{p(1-p)(w_1-w_2)}{\bar w}$. If $w_1>w_2$ then $\Delta p>0$ and allele 1 increases to fixation; if $w_1<w_2$ it decreases to loss. Selection stops at the boundaries $p=0$ and $p=1$ where the polymorphism term $p(1-p)$ vanishes. The dynamics are monotone in $p$ and the allele with higher fitness eventually fixes. The factor $p(1-p)$ shows selection change is slow when one allele is rare or common.

## Diploid overdominance and equilibrium

With heterozygote advantage let $w_{AA}=1-s$, $w_{Aa}=1$ and $w_{aa}=1-t$ with $s,t\in(0,1)$. Mean fitness is $\bar w=p^2(1-s)+2p(1-p)+(1-p)^2(1-t)$, which simplifies to $1-sp^2-t(1-p)^2$. The change in allele frequency is $\Delta p=\frac{p(1-p)}{\bar w}[(w_{AA}-w_{Aa})p+(w_{Aa}-w_{aa})(1-p)]$. Substituting fitnesses gives $\Delta p=\frac{p(1-p)}{\bar w}[(-s)p+t(1-p)]$. Interior equilibrium requires $-sp+t(1-p)=0$, so $p^*=\frac{t}{s+t}$ and $1-p^*=\frac{s}{s+t}$. The equilibrium is stable because the bracket is positive for $p<p^*$ and negative for $p>p^*$; overdominance maintains both alleles. If $s=t$ then $p^*=1/2$.

## Derivation

### Mean fitness under selection

Mean fitness in the diploid model is $\bar w=p^2 w_{AA}+2p(1-p)w_{Aa}+(1-p)^2w_{aa}$. For overdominance with $w_{AA}=1-s$, $w_{Aa}=1$ and $w_{aa}=1-t$, this is $\bar w=1-s p^2-t(1-p)^2$. At the equilibrium $p^*=t/(s+t)$ mean fitness reaches a local maximum under viability selection because mean fitness increases whenever selection acts (Fisher's fundamental theorem in this simple one-locus setting). In directional selection where one homozygote has the highest fitness, mean fitness increases monotonically to the fittest genotype except for mutation-selection balance. The quantity $\bar w$ also gives the normalization denominator in the recursion for genotype frequencies after selection.

## Worked example

Take haploid fitnesses $w_1=1.2$ and $w_2=0.8$ with initial $p=0.3$. Then $\bar w=0.3\cdot 1.2+0.7\cdot 0.8=0.36+0.56=0.92$ and $p'=0.36/0.92\approx 0.3913$, so allele 1 increases because $w_1>w_2$. For diploid overdominance with $s=0.2$, $t=0.3$ and $p=0.4$, the equilibrium is $p^*=0.3/(0.2+0.3)=0.6$. Mean fitness with $q=0.6$ is $\bar w=1-0.2(0.16)-0.3(0.36)=1-0.032-0.108=0.86$. At equilibrium $p=0.6$ and $q=0.4$, mean fitness is $1-0.2(0.36)-0.3(0.16)=1-0.072-0.048=0.88$, higher than at $p=0.4$.

## Counterexample and limitations

Constant fitnesses ignore frequency-dependent selection, which is common in host-pathogen interactions and sexual selection; with frequency dependence the simple equilibrium formulas fail. Overdominance also ignores the mutation load and finite population drift that can fix an allele even under balancing selection. Mean fitness increases under viability selection only when fitnesses are constant; if fitness depends on density or frequency, mean fitness need not increase every generation. Finally, the one-locus two-allele recursion assumes random mating; inbreeding changes genotype frequencies and slows or prevents the simple Hardy-Weinberg-based recursion.

### Common mistake

Students often write mean fitness for overdominance as $1-s p-t(1-p)$ instead of $1-s p^2-t(1-p)^2$, forgetting that the selection coefficients multiply homozygote frequencies. Another mistake is to set the equilibrium condition using allele frequencies rather than genotype fitness differences: $\Delta p=0$ gives $p^*=t/(s+t)$, not $s/(s+t)$. Finally, they may think the fittest genotype fixes under overdominance; heterozygotes have the highest fitness so neither homozygote fixes.

## Related concepts

This lesson builds on Hardy-Weinberg equilibrium. It leads to mutation-selection balance, evolutionary game theory and the evolution of cooperation.
