# Discrete memoryless channels and transition matrices

A discrete memoryless channel specifies the conditional law of one output symbol given one input symbol, and successive uses are conditionally independent. Its transition matrix is the central object for computing output distributions, conditional entropy and mutual information.

## Discrete memoryless channels and transition matrices

A discrete memoryless channel consists of a finite input alphabet $\mathcal X$, a finite output alphabet $\mathcal Y$ and a stochastic matrix $W(y\mid x)$ with $W(y\mid x)\ge 0$ and $\sum_{y\in\mathcal Y}W(y\mid x)=1$ for every input $x$. Memorylessness means that for a sequence of inputs $x^n$ the output law factors as
$$p(y^n\mid x^n)=\prod_{i=1}^n W(y_i\mid x_i).$$
For an input distribution $p(x)$ the joint law is $p(x,y)=p(x)W(y\mid x)$ and the output marginal is $r(y)=\sum_x p(x)W(y\mid x)$.

## Channel composition and conditional output entropy

Given an input distribution $p(x)$ the conditional output entropy is the average row entropy
$$H(Y\mid X)=\sum_x p(x)H(W(\cdot\mid x))=-\sum_{x,y}p(x)W(y\mid x)\log_2 W(y\mid x).$$
The mutual information per channel use is $I(X;Y)=H(Y)-H(Y\mid X)$ where $H(Y)$ uses the output marginal $r$. If a channel $W_1$ is followed by a channel $W_2$ the composition is $W_2(y\mid x)=\sum_z W_1(z\mid x)W_2(y\mid z)$ and remains a discrete memoryless channel because the inner state is summed out at each use.

## Worked evaluations and zero-error support

To evaluate a channel on an input distribution first form the joint masses $p(x)W(y\mid x)$ and sum rows for the output marginal. A channel has zero-error distinguishability only when output sets are disjoint: if two inputs share a positive-probability output some ambiguity remains. For a binary channel with transition probabilities $W(1\mid 0)$ and $W(1\mid 1)$ the output one-probability is $r(1)=p(0)W(1\mid 0)+p(1)W(1\mid 1)$ and the two conditional entropies are $h_2(W(1\mid 0))$ and $h_2(W(1\mid 1))$.

## Derivation

For a discrete memoryless channel, memorylessness factors the block law as $p(y^n\mid x^n)=\prod_{i=1}^n W(y_i\mid x_i)$. For an input distribution $p(x)$ the output marginal is $r(y)=\sum_x p(x)W(y\mid x)$, and averaging the row entropies gives
$$H(Y\mid X)=\sum_x p(x)H(W(\cdot\mid x))=-\sum_{x,y}p(x)W(y\mid x)\log_2 W(y\mid x).$$
Hence $I(X;Y)=H(Y)-H(Y\mid X)=\sum_{x,y}p(x)W(y\mid x)\log_2(W(y\mid x)/r(y))$. Composing $W_1$ followed by $W_2$ gives $W_2(y\mid x)=\sum_z W_1(z\mid x)W_2(y\mid z)$.

## Worked example

Consider a binary memoryless channel with $W(1\mid 0)=1/4$, $W(1\mid 1)=3/4$ and input distribution $p(0)=3/4$, $p(1)=1/4$. The output one-probability is
$$r(1)=\tfrac34\cdot\tfrac14+\tfrac14\cdot\tfrac34=\tfrac{3}{16}+\tfrac{3}{16}=\tfrac38.$$
The joint probability $P(X=1,Y=0)$ is $p(1)W(0\mid 1)=\tfrac14\cdot\tfrac14=\tfrac1{16}$. The output entropy is $H(Y)=h_2(3/8)=0.954434$ bits and $H(Y\mid X)=\tfrac34 h_2(1/4)+\tfrac14 h_2(3/4)=h_2(1/4)=0.811278$ bits because $h_2(3/4)=h_2(1/4)$. Thus $I(X;Y)=0.954434-0.811278=0.143156$ bits.

## Counterexample

Uniform input does not always maximize mutual information. For a binary channel with $W(1\mid 0)=0$ and $W(1\mid 1)=1/2$, uniform input gives output probability $1/4$ and mutual information $h_2(1/4)-\tfrac12 h_2(1/2)=0.811278-0.5=0.311278$ bits. Choosing $p(1)=0.4$ gives output probability 0.2 and $I=h_2(0.2)-0.4=0.721928-0.4=0.321928$ bits, which is larger. The channel is not symmetric so uniform input is not optimal.

### Common mistake

A common mistake is to compute mutual information as $H(Y)-H(X)$ instead of $H(Y)-H(Y\mid X)$, or to forget the input distribution when forming the output marginal. Another error is to assume memoryless factorization for a channel with feedback or memory; the product law $p(y^n\mid x^n)=\prod W(y_i\mid x_i)$ is part of the definition and must be checked.

## Related concepts

This lesson builds on mutual information and transition matrices and leads to binary symmetric and erasure channels, channel capacity and joint typicality.
