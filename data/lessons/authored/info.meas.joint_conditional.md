# Joint and conditional Shannon entropy

Joint entropy measures the total uncertainty of a random pair while conditional entropy measures the uncertainty that remains in one variable after another is observed. The two quantities are tied by the chain rule and are the building blocks of mutual information and channel analysis.

## Joint entropy of a random pair

Let $(X,Y)$ be a pair of discrete random variables on finite alphabets $\mathcal X$ and $\mathcal Y$ with joint probability mass function $p(x,y)$. The joint Shannon entropy in bits is
$$H(X,Y) = -\sum_{x\in\mathcal X}\sum_{y\in\mathcal Y} p(x,y)\log_2 p(x,y).$$
Because $p(x,y)\le 1$ every term is nonnegative, so $H(X,Y)\ge 0$. The bound $H(X,Y)\le \log_2(|\mathcal X||\mathcal Y|)$ follows from concavity of entropy and is attained exactly when the pair is uniform on the product alphabet. Joint entropy is extensive only for independent variables; dependence reduces the value.

## Conditional entropy and the chain identity

For $p(x)>0$ define the conditional entropy
$$H(Y\mid X) = \sum_{x\in\mathcal X} p(x) H(Y\mid X=x) = -\sum_{x,y} p(x,y)\log_2\frac{p(x,y)}{p(x)}.$$
Adding and subtracting $-\sum p(x,y)\log_2 p(x)$ gives the chain identity $H(X,Y)=H(X)+H(Y\mid X)$. Equivalently $H(Y\mid X)=H(X,Y)-H(X)$. The conditional entropy is not symmetric in general: $H(Y\mid X)\ne H(X\mid Y)$ because the subtracted marginal differs. It vanishes if and only if $Y$ is a deterministic function of $X$ on the support.

## Joint tables and worked computations

From a joint table compute row sums $p_X(x)$ and column sums $p_Y(y)$ first. Then $H(X,Y)$ sums the four terms $-p(x,y)\log_2 p(x,y)$ and conditioning subtracts the appropriate marginal entropy. For example with probabilities $1/2,1/4,1/8,1/8$ the joint entropy is $0.5+0.5+0.375+0.375=1.75$ bits. The marginal $X$ takes values with probabilities $3/4$ and $1/4$, so $H(X)=h_2(1/4)=0.811278$ bits and $H(Y\mid X)=1.75-0.811278=0.938722$ bits.

## Derivation

Start from $H(X,Y)=-\sum_{x,y}p(x,y)\log_2 p(x,y)$ and substitute $p(x,y)=p(x)p(y\mid x)$. Splitting the logarithm gives
$$H(X,Y)=-\sum_{x,y}p(x,y)\log_2 p(x)-\sum_{x,y}p(x,y)\log_2 p(y\mid x).$$
The first sum is $H(X)$ because summing $p(y\mid x)$ over $y$ gives one. The second sum is the average conditional entropy $H(Y\mid X)$. Hence $H(X,Y)=H(X)+H(Y\mid X)$, and subtracting $H(X)$ gives $H(Y\mid X)=H(X,Y)-H(X)$.

## Worked example

For the joint distribution $p(0,0)=1/2$, $p(0,1)=1/4$, $p(1,0)=1/8$ and $p(1,1)=1/8$ compute the joint and conditional entropies. Direct evaluation gives
$$H(X,Y)=\tfrac12\cdot 1+\tfrac14\cdot 2+\tfrac18\cdot 3+\tfrac18\cdot 3=\tfrac74=1.75\text{ bits}.$$
The $X$ marginal is $(3/4,1/4)$ so $H(X)=h_2(1/4)=0.811278$ bits. The chain identity then yields
$$H(Y\mid X)=H(X,Y)-H(X)=1.75-0.811278=0.938722\text{ bits}.$$
Checking row by row: row $X=0$ has conditional law $(2/3,1/3)$ with entropy $h_2(1/3)=0.918296$ bits weighted by $3/4$ to give 0.688722, while row $X=1$ is uniform with entropy 1 bit weighted by $1/4$ to give 0.25. The sum is again 0.938722 bits, so the two methods agree.

## Counterexample

The identity $H(X,Y)=H(X)+H(Y\mid X)$ requires the correct marginal on the right. In the same table $H(X,Y)-H(Y)=1.75-0.954434=0.795566$ bits, which is $H(X\mid Y)$ and not $H(Y\mid X)=0.938722$ bits. Subtracting the wrong marginal silently computes the wrong conditional entropy because conditioning is not symmetric.

### Common mistake

Students often write $H(Y\mid X)=H(X,Y)-H(X)$ and then substitute the marginal of $Y$ by mistake, or assume $H(Y\mid X)=H(X\mid Y)$. Always identify which variable is conditioned and subtract the entropy of the conditioning variable.

## Related concepts

This lesson builds on entropy of a discrete random variable and provides the notation for chain rules, mutual information and channel capacity.
