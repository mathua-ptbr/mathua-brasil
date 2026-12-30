# Mutation-selection balance and quasispecies error threshold

Mutation constantly introduces deleterious alleles while selection removes them. At equilibrium the frequency of a deleterious allele reflects a balance between input by mutation and loss by selection. For RNA viruses and other replicating genomes, too high a mutation rate can destroy the advantage of the fittest sequence, producing an error threshold beyond which genetic information is lost in a mutant cloud called a quasispecies.

## Model assumptions

Consider a large population with no drift, constant selection and mutation rates small enough that double mutants can be neglected. For haploid deleterious allele frequency $q$, mutation from wild type to mutant occurs at rate $\mu$ per generation and selection against the mutant has coefficient $s>0$, giving equilibrium $q^*\approx \mu/s$ when $q$ is small. For a diploid deleterious allele with dominance coefficient $h$, genotype fitnesses are 1, $1-hs$ and $1-s$; for partial dominance $h>0$ the equilibrium is $q^*\approx\frac{\mu}{hs}$ in the weak-selection approximation. For the quasispecies model consider a master sequence with fitness superiority $\sigma>1$ over a mutant cloud, genome length $L$ sites and equal per-site mutation rate $u$; the error threshold is $u_c\approx\frac{\ln\sigma}{L}$ per site.

## Derivation

### Haploid mutation-selection balance

Let $q$ be the frequency of a deleterious allele and $1-q$ the wild-type frequency. In one generation mutation converts a fraction $\mu$ of wild-type alleles to deleterious, while selection reduces the relative frequency of deleterious alleles by factor $1-s$ relative to wild type. At mutation-selection equilibrium the gain by mutation $\mu(1-q)$ balances the loss by selection approximately $s q(1-q)$ for weak selection, giving $q^*\approx\mu/s$. For small mutation and selection coefficients the exact equilibrium differs from this leading term only at higher order; in the standard haploid model the equilibrium frequency is proportional to $\mu$ and inversely proportional to $s$ when $\mu\ll s$. The equilibrium frequency is proportional to mutation rate and inversely proportional to selection coefficient. When $s\to 0$ selection cannot purge the allele and $q^*$ approaches one.

## Diploid partial dominance and mutation load

In a diploid population with deleterious allele frequency $q$ and fitnesses $w_{AA}=1$, $w_{Aa}=1-hs$, $w_{aa}=1-s$ where $h$ is the dominance coefficient of the deleterious allele, mutation at rate $\mu$ per allele enters the allele frequency recursion and selection removes it. For partial dominance $h>0$ the equilibrium in the weak-selection approximation is $q^*\approx\frac{\mu}{hs}$. A smaller $h$ means the allele is more recessive, so selection acts weakly in heterozygotes and the equilibrium frequency is higher. For a completely recessive allele $h=0$ the leading balance is between mutation and selection in homozygotes and gives $q^*\approx\sqrt{\mu/s}$ instead. The difference shows that dominance strongly affects the mutation load. Mean population fitness at equilibrium is $\bar w\approx 1-2\mu$ for partial dominance when mutations are rare, largely independent of $s$ and $h$.

## Eigen error threshold for quasispecies

In the quasispecies model a master sequence of genome length $L$ replicates with superiority $\sigma$ over mutants but each replicated site mutates with probability $u$. The probability that a copy of the master sequence is copied without any mutation is approximately $(1-u)^L\approx e^{-uL}$ for small $u$. Error catastrophe occurs when the mutation rate is high enough that the master sequence's effective reproduction advantage is overwhelmed by mutation away from it. The error threshold condition is $\sigma(1-u)^L\approx 1$, which for small $uL$ gives $u_c\approx\frac{\ln\sigma}{L}$ per site. Genomes with more sites $L$ have a lower per-site threshold, which is one reason RNA viruses with error-prone polymerases face limits on genome length. Above $u_c$ the population delocalizes over sequence space and the master sequence is lost from the quasispecies cloud.

## Worked example

Take a haploid deleterious allele with mutation rate $\mu=2\times 10^{-5}$ and selection coefficient $s=0.02$. Then $q^*\approx\mu/s=2\times 10^{-5}/0.02=10^{-3}$. Expressed in units of $10^{-5}$ this is 100 units of $10^{-5}$. For a diploid partially dominant allele with the same $\mu=2\times 10^{-5}$, $s=0.02$ and $h=0.5$, $q^*\approx\mu/(hs)=2\times 10^{-5}/(0.5\cdot 0.02)=2\times 10^{-5}/0.01=0.002$, twice the haploid value because selection against heterozygotes is only half as strong. For a quasispecies with superiority $\sigma=4$ and genome length $L=200$, the per-site error threshold is $u_c\approx\ln 4/200=1.3863/200\approx 0.00693$, or 6.93 in units of $10^{-3}$ per site.

## Counterexample and limitations

The approximations $q^*=\mu/s$ and $q^*=\mu/(hs)$ assume small mutation rate and weak selection; when $\mu$ is comparable to $s$ or selection coefficients are large, exact recursion must be used. Recessive alleles require the square-root balance $\sqrt{\mu/s}$ and the partial-dominance formula fails badly at $h=0$. The Eigen error threshold formula $\ln\sigma/L$ uses equal per-site mutation rates and a single master sequence; rugged fitness landscapes and recombination change the threshold. Treating the quasispecies as a single sequence instead of a mutation cloud leads to wrong predictions for viral populations. Finally, mutation-selection balance without drift assumes infinite population; in small populations drift can fix deleterious alleles by chance.

### Common mistake

Students often apply $q^*=\mu/(hs)$ to a completely recessive allele $h=0$, which makes the denominator zero and predicts infinite frequency. The correct recessive balance gives $q^*\approx\sqrt{\mu/s}$. Another mistake is to write the error threshold as $\ln\sigma\cdot L$ instead of dividing by $L$; longer genomes should have a smaller per-site threshold, not larger. Finally, they may confuse mutation rate per genome with mutation rate per site when applying $\ln\sigma/L$.

## Related concepts

This lesson builds on natural selection and Hardy-Weinberg equilibrium. It leads to viral evolution, molecular clocks and population-genetic models of genetic load.
