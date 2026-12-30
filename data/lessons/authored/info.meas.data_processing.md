# Markov chains and the data-processing inequality

A deterministic or stochastic processing of data cannot create new information about a source. The data-processing inequality makes this precise for KL divergence and mutual information whenever the variables form a Markov chain.

## Markov chains and the data-processing inequality

A triple $X-Y-Z$ forms a Markov chain when $I(X;Z\mid Y)=0$, equivalently $p(x,z\mid y)=p(x\mid y)p(z\mid y)$ whenever $p(y)>0$. For any such chain the data-processing inequality states
$$I(X;Z)\le I(X;Y)$$
and more generally $I(X;Z)\le I(X^m;Y^n)$ under local processing. The proof uses the chain rule: $I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y)=I(X;Y)$ by the Markov condition, and also $I(X;Y,Z)=I(X;Z)+I(X;Y\mid Z)\ge I(X;Z)$, because conditional mutual information is nonnegative.

## Contraction of relative entropy and mutual information

At the distribution level, processing by a channel $W(z\mid y)$ gives output laws $p_Z$ and $q_Z$. The data-processing inequality for relative entropy is
$$D(p_Z\Vert q_Z)\le D(p_Y\Vert q_Y).$$
It follows by writing the joint divergence $D(p_{YZ}\Vert q_{YZ})$ via the chain rule in two ways and applying nonnegativity of conditional KL divergence. Mutual information is the divergence between a joint law and the product of marginals, so it inherits contraction under any channel from $Y$ to $Z$. Equality in mutual-information contraction occurs when the processing preserves all information about $X$, which is the sufficient-statistic condition $I(X;Y\mid Z)=0$.

## Cascaded channels and equality conditions

For binary symmetric channels in series with crossovers $e_1$ and $e_2$ the composition is again a binary symmetric channel with effective crossover
$$e_{\mathrm{eff}}=e_1+e_2-2e_1e_2.$$
With uniform input the mutual information after the cascade is $I(X;Z)=1-h_2(e_{\mathrm{eff}})$. Since $e_{\mathrm{eff}}\ge e_1$ for $e_2\in[0,1/2]$ the divergence loss is visible. For a general Markov chain equality $I(X;Z)=I(X;Y)$ holds if and only if $X-Y-Z$ is a Markov chain and $I(X;Y\mid Z)=0$, meaning $Z$ is a sufficient statistic for $X$.

## Derivation

For a Markov chain $X-Y-Z$ the conditional mutual information $I(X;Z\mid Y)$ vanishes. Expanding $I(X;Y,Z)$ in two orders of the chain rule gives
$$I(X;Y)+I(X;Z\mid Y)=I(X;Z)+I(X;Y\mid Z).$$
Both conditional mutual informations are nonnegative, so dropping them yields $I(X;Z)\le I(X;Y)$. At the level of distributions, the same two-order expansion of $D(p_{YZ}\Vert q_{YZ})$ and nonnegativity of conditional divergence gives $D(p_Z\Vert q_Z)\le D(p_Y\Vert q_Y)$.

## Worked example

Cascade two binary symmetric channels each with crossover $1/4$. The effective crossover is
$$e_{\mathrm{eff}}=\tfrac14+\tfrac14-2\cdot\tfrac14\cdot\tfrac14=\tfrac12-\tfrac18=\tfrac38.$$
The input is uniform so before the second channel $I(X;Y)=1-h_2(1/4)=0.188722$ bits. After both channels $I(X;Z)=1-h_2(3/8)=1-0.954434=0.045566$ bits. The inequality $0.045566\le 0.188722$ holds with a strict loss of 0.143156 bits. A direct check of the effective crossover comes from enumerating whether an odd number of the two independent bit flips occurs.

## Counterexample

The data-processing inequality requires the Markov structure or a processing channel. Let $X$ be a fair bit, let $Y$ be an independent fair noise bit and set $Z=X\oplus Y$. Then $Y$ alone gives $I(X;Y)=0$, while $Z$ determines $X$ so $I(X;Z)=1$. The triple $X,Y,Z$ does not satisfy $p(z\mid x,y)=p(z\mid y)$ in the required chain $X-Y-Z$, so there is no contradiction.

### Common mistake

A common misuse is to apply $I(X;Z)\le I(X;Y)$ when $Z$ depends on both $X$ and $Y$ in a way that violates $X-Y-Z$. Another error is to write the inequality backwards, claiming that processing increases information because the output looks cleaner. Post-processing can only discard information in the sense of expected mutual information.

## Related concepts

This lesson builds on conditional mutual information and Markov chains and prepares Fano's inequality, channel coding converses and rate-distortion bounds.
