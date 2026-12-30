# Weakly symmetric channels and uniform capacity

Many channels of practical interest have rows that are permutations of each other and equal column sums. For these weakly symmetric channels the capacity optimization collapses to evaluating one row entropy because uniform input is optimal.

## Weakly symmetric channel definition

A discrete memoryless channel with transition matrix $W(y\mid x)$ is weakly symmetric when every row of $W$ is a permutation of every other row and all column sums $\sum_x W(y\mid x)$ are equal. A symmetric channel is the special case where columns are also permutations of each other. These symmetry conditions are hypotheses: they must be verified before applying the short capacity formula. A channel with identical rows $(1,0)$ has rows that are permutations of each other but column sums 2 and 0 are unequal, so it is not weakly symmetric.

## Uniform input capacity formula

For a weakly symmetric channel with $m=|\mathcal Y|$ outputs and equal row entropy $H_{\mathrm{row}}=H(W(\cdot\mid x))$, uniform input over the input alphabet produces a uniform output distribution because equal column sums distribute total mass evenly. Therefore
$$C=\log_2 m-H_{\mathrm{row}}.$$
The upper bound holds for every input because $H(Y)\le\log_2 m$ and $H(Y\mid X)=\sum_x p(x)H(\text{row}_x)=H_{\mathrm{row}}$ is independent of $p(x)$. Uniform input attains both bounds simultaneously, so it is optimal.

## Row entropy and capacity examples

For a ternary row that is a permutation of $(1/2,1/4,1/4)$ the row entropy is 1 bit and the capacity is $\log_2 3-1=0.584963$ bits per use. For a binary symmetric channel with crossover $\epsilon$ the row entropy is $h_2(\epsilon)$ and capacity is $1-h_2(\epsilon)$. For a noiseless channel on $m$ symbols the row is deterministic with row entropy zero and capacity $\log_2 m$ bits per use, which is the maximum possible.

## Derivation

When every row of $W$ is a permutation of every other row, they share the same row entropy $H_{\mathrm{row}}$, so $H(Y\mid X)=\sum_x p(x)H_{\mathrm{row}}=H_{\mathrm{row}}$ for every input law. When all column sums are equal, uniform input produces $r(y)=\frac1{|\mathcal X|}\sum_x W(y\mid x)$, which is uniform over the $m$ outputs, so $H(Y)=\log_2 m$. Therefore
$$I(X;Y)=H(Y)-H(Y\mid X)\le\log_2 m-H_{\mathrm{row}},$$
with equality for uniform input, and $C=\log_2 m-H_{\mathrm{row}}$.

## Worked example

Consider a weakly symmetric ternary channel whose rows are cyclic permutations of $(1/2,1/4,1/4)$. Each row has entropy
$$H_{\mathrm{row}}=-\tfrac12\log_2\tfrac12-2\cdot\tfrac14\log_2\tfrac14=0.5+0.5=1\text{ bit}.$$
The channel is weakly symmetric because every row is a permutation of the others and the column sums are equal. Capacity is $\log_2 3-1=1.584963-1=0.584963$ bits per use. For a binary symmetric channel with crossover $1/4$ the row entropy is $h_2(1/4)=0.811278$ bits and capacity is $1-0.811278=0.188722$ bits per use.

## Counterexample

The channel with both rows equal to $(1,0)$ has rows that are permutations of each other, yet its column sums are 2 and 0 and its capacity is 0 because the output is always 0 regardless of input. Applying the row-entropy formula blindly would give $\log_2 2-0=1$ bit, which is false. The equal-column-sum hypothesis is what forces the uniform output under uniform input.

### Common mistake

A common mistake is to apply $C=\log_2|\mathcal Y|-H_{\mathrm{row}}$ to any matrix whose rows look similar without checking the column-sum condition. Another error is to use the output alphabet size of one row only when some columns are never reachable; column sums equal and positive are needed for the full output alphabet to be active.

## Related concepts

This lesson builds on channel capacity and DMC matrices and supports capacity calculations for binary symmetric channels and Gaussian analogies.
