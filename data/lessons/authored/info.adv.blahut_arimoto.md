# Blahut-Arimoto alternating optimization

The Blahut-Arimoto algorithm computes the capacity of a discrete memoryless channel by alternating updates of the input distribution and an auxiliary posterior over the input given the output. It is a concrete instance of alternating convex optimization with monotone convergence.

## Blahut-Arimoto iteration for channel capacity

Let $W(y\mid x)$ be a channel with finite input and output alphabets. Start from any strictly positive input distribution $q^{(0)}(x)$. At iteration $k$ compute the output distribution
$$r^{(k)}(y)=\sum_x q^{(k)}(x)W(y\mid x)$$
and the auxiliary posterior
$$Q^{(k)}(x\mid y)=\frac{q^{(k)}(x)W(y\mid x)}{r^{(k)}(y)}$$
whenever $r^{(k)}(y)>0$. The next input distribution is
$$q^{(k+1)}(x)=\frac{q^{(k)}(x)\,2^{D(W(\cdot\mid x)\Vert r^{(k)})}}{\sum_{x'}q^{(k)}(x')\,2^{D(W(\cdot\mid x')\Vert r^{(k)})}}.$$
Equivalently the update multiplies the current input probability by the exponential of the divergence of that input row from the current output distribution and renormalizes.

## Alternating optimization and convergence

The identity
$$I(q,W)=\max_{Q(x\mid y)}\sum_{x,y}q(x)W(y\mid x)\log_2\frac{Q(x\mid y)}{q(x)}$$
is a variational representation of mutual information where the maximum over $Q$ is attained at the true posterior. Alternating maximization over $Q$ and $q$ gives the Blahut-Arimoto steps. The objective $I(q^{(k)},W)$ increases monotonically and converges to the channel capacity $C=\max_q I(q,W)$. The sequence converges geometrically near a unique optimum when the maximizer is unique and at a rate governed by the second derivative of mutual information. Arimoto extended the same iteration to rate-distortion and other convex information problems.

## Output update and auxiliary posterior

The output update $r(y)=\sum_x q(x)W(y\mid x)$ is just the marginal law of $Y$ under the current input law. The posterior $Q(x\mid y)=q(x)W(y\mid x)/r(y)$ is Bayes' rule normalized over inputs. For a binary channel with $W(1\mid 0)=a$, $W(1\mid 1)=b$ and $q(0)=q_0$ one has $r(1)=q_0a+(1-q_0)b$ and $Q(0\mid 1)=q_0a/r(1)$. At a capacity-achieving fixed point the updated input law equals the old one, so every active input symbol has the same divergence $D(W(\cdot\mid x)\Vert r)=C$ and inactive symbols have smaller divergence.

## Derivation

Start from $I(q,W)=\sum_{x,y}q(x)W(y\mid x)\log_2(W(y\mid x)/r(y))$ with $r(y)=\sum_x q(x)W(y\mid x)$. Maximizing over the posterior $Q(x\mid y)$ at fixed $q$ gives Bayes' rule $Q(x\mid y)=q(x)W(y\mid x)/r(y)$. Maximizing over $q$ with $r$ held fixed in the denominator gives
$$q^{(k+1)}(x)\propto q^{(k)}(x)\,2^{D(W(\cdot\mid x)\Vert r^{(k)})},$$
the renormalized exponential-divergence update. Alternating the two maximizations cannot decrease the objective, and at a fixed point every active input symbol has the same divergence $D(W(\cdot\mid x)\Vert r)=C$.

## Worked example

Consider a binary channel with $W(1\mid 0)=1/4$, $W(1\mid 1)=3/4$ and initial input $q(0)=3/4$, $q(1)=1/4$. The output probability is
$$r(1)=\tfrac34\cdot\tfrac14+\tfrac14\cdot\tfrac34=\tfrac{3}{16}+\tfrac{3}{16}=\tfrac38.$$
The auxiliary posterior for input 0 given output 1 is
$$Q(0\mid 1)=\frac{(3/4)(1/4)}{3/8}=\frac{3/16}{3/8}=\frac12.$$
The mutual information at this input is $I(q,W)=H(3/8)-\tfrac34 h_2(1/4)-\tfrac14 h_2(3/4)=0.954434-0.811278=0.143156$ bits. Because the rows are symmetric and the optimum is uniform, the update moves $q$ toward $(1/2,1/2)$ where the mutual information reaches capacity $1-h_2(1/4)=0.188722$ bits.

## Counterexample

One Blahut-Arimoto update does not reach capacity for an asymmetric channel. Consider the binary channel with $W(1\mid 0)=0$ and $W(1\mid 1)=1/2$, where uniform input gives mutual information 0.311278 bits while capacity is higher. Computing the divergence of each row from the uniform output $r(1)=1/4$ gives different values for the two inputs, so the multiplicative update changes the input probabilities and increases mutual information. A single step remains below the optimum, and convergence requires repeated alternating updates.

### Common mistake

A common mistake is to compute $Q(x\mid y)$ using the updated input distribution instead of the current $q^{(k)}$, or to normalize $Q$ over outputs rather than over inputs. Another error is to set $r(y)$ by dividing by the number of outputs instead of marginalizing $q(x)W(y\mid x)$. The algorithm requires both updates in the correct order and uses the current iterate at each step.

## Related concepts

This lesson builds on channel capacity and alternating optimization and connects to KL divergence, convex duality and rate-distortion computation.
