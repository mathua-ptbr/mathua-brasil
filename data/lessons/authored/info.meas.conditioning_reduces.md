# Conditioning reduces entropy and subadditivity

Observing side information cannot increase expected uncertainty. Formally $H(X\mid Y)\le H(X)$ and $H(X,Y)\le H(X)+H(Y)$ are two faces of the same nonnegativity statement for mutual information, with equality characterized by independence.

## Conditioning cannot increase entropy

For discrete variables $X$ and $Y$ on finite alphabets,
$$H(X\mid Y)=H(X,Y)-H(Y)=H(X)-I(X;Y)\le H(X).$$
The proof is immediate from $I(X;Y)=D(p_{XY}\Vert p_Xp_Y)\ge 0$ by Gibbs' inequality. Equality holds if and only if $X$ and $Y$ are independent. The same argument gives $H(X\mid Y,Z)\le H(X\mid Y)$ because conditioning is averaging a conditional entropy functional over the distribution of $Y$ and adding $Z$ can only remove uncertainty.

## Subadditivity of joint entropy

Because $H(X,Y)=H(X)+H(Y\mid X)\le H(X)+H(Y)$, joint entropy is subadditive. The slack $H(X)+H(Y)-H(X,Y)=I(X;Y)$ is exactly the mutual information. For $n$ variables repeatedly applying the chain rule gives $H(X_1,\dots,X_n)\le \sum_i H(X_i)$ with equality if and only if the variables are mutually independent. Joint entropy is also nonnegative for discrete variables and at most the logarithm of the support size.

## Equality conditions and redundant conditioning

Equality $H(X\mid Y)=H(X)$ requires $I(X;Y)=0$, which for finite discrete variables is equivalent to independence of $X$ and $Y$. Conditioning on a variable $Z$ that is a deterministic function of $X$ drives $H(X\mid Z)$ to zero. Conditioning on a variable that is independent of $X$ leaves the entropy unchanged. When $Y$ is a noisy observation the reduction $I(X;Y)$ is strictly positive whenever the channel reveals any information about $X$.

## Derivation

Gibbs' inequality gives $I(X;Y)=D(p_{XY}\Vert p_Xp_Y)\ge0$ with equality if and only if $p_{XY}=p_Xp_Y$. Since $I(X;Y)=H(X)-H(X\mid Y)$, this inequality rearranges to $H(X\mid Y)\le H(X)$. Adding and subtracting $H(Y)$ gives $H(X,Y)=H(X)+H(Y\mid X)\le H(X)+H(Y)$, which is subadditivity. Applying the same nonnegativity to the conditional laws for each value of $Y$ gives $H(X\mid Y,Z)\le H(X\mid Y)$.

## Worked example

Let $X$ be a fair bit and let $Y$ be $X$ passed through a binary symmetric channel with error probability $1/4$. Then $H(X)=1$ bit. Because $X$ is uniform the posterior given either output value is also Bernoulli with error probability $1/4$ toward the transmitted bit, so every conditional distribution has entropy $h_2(1/4)=0.811278$ bits. Hence $H(X\mid Y)=0.811278$ bits and the reduction is
$$H(X)-H(X\mid Y)=1-0.811278=0.188722\text{ bits}=I(X;Y).$$
For subadditivity test a $2\times 2$ joint law with counts 4,2,1,1 out of 8. Direct computation gives $H(X)+H(Y)-H(X,Y)>0$, matching the mutual information of the table.

## Counterexample

It is possible for a particular conditioning event to have conditional entropy larger than $H(X)$. Let $X$ take values 0,1,2 with probabilities 0.8,0.1,0.1, so $H(X)=0.921928$ bits. Let $Y=1$ exactly when $X\in\{1,2\}$. Then $H(X\mid Y=1)=1$ bit, which exceeds $H(X)$. Averaging over $Y$ gives $0.2\cdot 1+0.8\cdot 0=0.2\le H(X)$, so the inequality is about the expectation rather than every single event.

### Common mistake

Students sometimes state that conditioning never increases any conditional entropy or that $H(X,Y)$ is always less than each marginal. The average inequality $H(X\mid Y)\le H(X)$ is correct while individual conditioning values may exceed $H(X)$. Also $H(X,Y)\ge \max(H(X),H(Y))$ holds for discrete variables, so thinking joint entropy can fall below a marginal is another misconception.

## Related concepts

This lesson builds on concavity and log-sum inequalities and supports mutual information, subadditivity and the data-processing inequality.
