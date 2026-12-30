# Chain rules for entropy and information

The chain rule expands the entropy of a sequence or a conditional tuple into a sum of one-dimensional conditional entropies. It is the exact algebraic identity behind source coding limits, mutual-information decompositions and the entropy rate of a stochastic process.

## Block entropy chain rule

For any finite sequence $X_1,\dots,X_n$ on finite alphabets the joint probability factors as $p(x^n)=\prod_{i=1}^n p(x_i\mid x^{i-1})$, where $x^{i-1}=(x_1,\dots,x_{i-1})$. Taking $-\log_2$ and expectation gives
$$H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1}),$$
with the convention $H(X_1\mid\varnothing)=H(X_1)$. If the variables are independent the conditional terms collapse to $H(X_i)$ and the block entropy is the sum of the marginal entropies.

## Conditional chain rules for joint and conditional entropy

Conditioning every entropy on the same variable $Z$ preserves the telescoping argument because $p(x^n,y\mid z)=\prod p(x_i\mid x^{i-1},y,z)p(y\mid z)$. The resulting rules include
$$H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$$
and, more generally, $H(X_1,\dots,X_n\mid Z)=\sum H(X_i\mid X^{i-1},Z)$. These identities hold whenever the relevant conditioning events have positive probability, and extended values are handled by continuity.

## Mutual information chain rule and block consequences

Mutual information is a difference of entropies, so the chain rule transfers to it. Expanding $H(X_1,X_2,Y)$ in two orders yields
$$I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y\mid X_1).$$
Iterating gives $I(X^n;Y)=\sum_i I(X_i;Y\mid X^{i-1})$. For an iid source with symbol entropy $h$ bits, the block entropy of $n$ symbols is $nh$ bits, which is the finite-length form of the source coding rate $h$ bits per symbol.

## Derivation

Factor the block probability as $p(x^n)=\prod_{i=1}^n p(x_i\mid x^{i-1})$ and take $-\log_2$. Taking expectation gives
$$H(X_1,\dots,X_n)=\sum_{i=1}^n H(X_i\mid X^{i-1}),$$
because each summand averages $-\log_2 p(X_i\mid X^{i-1})$. Conditioning every factor on $Z$ preserves the triangular factorization, so $H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$. Expanding the joint entropy in two orders and subtracting yields $I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y\mid X_1)$.

## Worked example

Take an iid source with symbol distribution $(1/2,1/4,1/4)$. Its single-symbol entropy is $H(X)=1.5$ bits. For a block of four independent symbols the chain rule gives
$$H(X_1,X_2,X_3,X_4)=\sum_{i=1}^4 H(X_i)=4\cdot 1.5=6\text{ bits}.$$
Now add conditioning. Suppose $H(X\mid Z)=2$ bits and $H(X,Y\mid Z)=5$ bits. The conditional chain rule says $H(X,Y\mid Z)=H(X\mid Z)+H(Y\mid X,Z)$, hence $H(Y\mid X,Z)=5-2=3$ bits. The same value is obtained by writing the conditional joint mass on each fixed $z$ and summing the two conditional terms.

## Counterexample

The additive formula $H(X,Y)=H(X)+H(Y)$ fails without independence. Let $X$ be a fair bit and set $Y=X$. Then $H(X)=H(Y)=1$ bit but $H(X,Y)=H(X)=1$ bit, not 2 bits. A dependency-aware version of the expansion must include the conditional term $H(Y\mid X)=0$.

### Common mistake

A frequent error is to drop conditioning in the mutual-information chain rule and claim $I(X_1,X_2;Y)=I(X_1;Y)+I(X_2;Y)$. If $X_1=X_2$ is a fair bit and $Y=X_1$ then the left side is 1 bit while the right side is 2 bits. The second term must be $I(X_2;Y\mid X_1)$.

## Related concepts

This lesson follows joint and conditional entropy and prepares mutual information, conditional mutual information and the entropy rate of stationary processes.
