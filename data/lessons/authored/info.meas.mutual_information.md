# Mutual information and symmetry

Mutual information quantifies how many bits of one variable are revealed by observing another. It is symmetric, nonnegative and equal to the divergence between a joint law and the product of its marginals.

## Definition and symmetry of mutual information

For discrete variables $X$ and $Y$ with finite supports and joint law $p(x,y)$ the mutual information is
$$I(X;Y)=D(p_{XY}\Vert p_Xp_Y)=\sum_{x,y}p(x,y)\log_2\frac{p(x,y)}{p(x)p(y)}.$$
It satisfies the equivalent identities $I(X;Y)=H(X)+H(Y)-H(X,Y)=H(X)-H(X\mid Y)=H(Y)-H(Y\mid X)$. Swapping $x$ and $y$ leaves the sum unchanged, so $I(X;Y)=I(Y;X)$. Gibbs' inequality gives $I(X;Y)\ge 0$ with equality if and only if $p(x,y)=p(x)p(y)$ for every pair, which is independence.

## Mutual information from joint tables

Given a joint table, compute the row sums $p_X$ and column sums $p_Y$ before evaluating the logarithm terms. For a fair bit passed through a binary symmetric channel with crossover $\epsilon$ the output is again fair, so
$$I(X;Y)=1-h_2(\epsilon).$$
At $\epsilon=1/4$ this equals $1-h_2(1/4)=1-0.811278=0.188722$ bits. If the channel is noiseless $I=1$ bit and if the output is independent of the input $I=0$ bit. On a $2\times 2$ table the sum has four terms and each zero-probability cell contributes zero by the convention $0\log_2 0=0$.

## Chain rule and conditional decomposition

Conditioning on a variable turns joint information into a chain of single-variable terms:
$$I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y).$$
Equivalently $I(X;Z\mid Y)=I(X;Y,Z)-I(X;Y)$. When $Y$ and $Z$ are conditionally independent given $X$ the second term is zero. Mutual information also obeys $I(X;Y)=H(Y)-H(Y\mid X)$, so knowing $H(Y)$ and the residual uncertainty determines the revealed information and vice versa.

## Derivation

Start from $I(X;Y)=\sum_{x,y}p(x,y)\log_2[p(x,y)/(p(x)p(y))]$. Substituting $p(x,y)=p(x)p(y\mid x)$ cancels $p(x)$ and yields
$$I(X;Y)=\sum_{x,y}p(x,y)\log_2\frac{p(y\mid x)}{p(y)}=H(Y)-H(Y\mid X).$$
The defining sum is symmetric in $x$ and $y$, so $I(X;Y)=I(Y;X)$. Combining the two conditional forms gives $I(X;Y)=H(X)+H(Y)-H(X,Y)$. Gibbs' inequality applied to $D(p_{XY}\Vert p_Xp_Y)$ gives $I(X;Y)\ge0$ with equality if and only if $p(x,y)=p(x)p(y)$ everywhere.

## Worked example

Let $X$ be a fair binary input and let $Y$ be the output of a binary symmetric channel with crossover probability $1/4$. Then $P(Y=1)=1/2$ and $H(Y)=1$ bit. The conditional entropy is
$$H(Y\mid X)=\tfrac12 h_2(1/4)+\tfrac12 h_2(1/4)=h_2(1/4)=0.811278\text{ bits}.$$
Therefore $I(X;Y)=H(Y)-H(Y\mid X)=1-0.811278=0.188722$ bits. Equivalently the four joint probabilities are $3/8,1/8,1/8,3/8$, and summing $p(x,y)\log_2(p(x,y)/(p_X(x)p_Y(y)))$ gives the same value. Symmetry is visible because swapping the input and output roles keeps the channel matrix balanced.

## Counterexample

Zero correlation does not imply zero mutual information. Let $X$ be uniform on $\{-1,0,1\}$ and set $Y=X^2$. Then $\mathbb E[XY]=0$ so the covariance is zero, yet $Y$ is a function of $X$ and $H(Y)=h_2(1/3)=0.918296$ bits while $H(Y\mid X)=0$. Hence $I(X;Y)=0.918296$ bits, which refutes the claim that uncorrelated variables are independent.

### Common mistake

Students sometimes write $I(X;Y)=H(X)+H(Y)-H(X,Y)$ and then add the entropies even when the variables are dependent, or confuse mutual information with Pearson correlation. Mutual information is nonnegative in bits and vanishes exactly at independence, whereas zero covariance is only a necessary condition for independence when variables are Gaussian.

## Related concepts

This lesson builds on joint and conditional entropy and connects to KL divergence, conditional mutual information and the data-processing inequality.
