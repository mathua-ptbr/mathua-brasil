# Fano's inequality and error bounds

Fano's inequality converts a bound on decoding error probability into an upper bound on the conditional entropy of the message given the channel output. It is the bridge between information entropy and error probability in converse proofs.

## Fano's inequality and error probability

Let $S$ be a random variable on a finite alphabet of size $M$ and let $\hat S(Y)$ be an estimator. Define the error probability $P_e=\Pr(\hat S(Y)\ne S)$. Fano's inequality states
$$H(S\mid Y)\le h_2(P_e)+P_e\log_2(M-1)\le 1+P_e\log_2 M.$$
The proof introduces the error indicator $E=\mathbf 1\{\hat S(Y)\ne S\}$ and applies the chain rule to $H(S,E\mid Y)=H(E\mid Y)+H(S\mid E,Y)$. The error term contributes $h_2(P_e)$ while the no-error term is zero and the error term is bounded by $\log_2(M-1)$.

## Converse bound on decoding error

Rearranging Fano's inequality for $M\ge 3$ gives a lower bound on error probability
$$P_e\ge\frac{H(S\mid Y)-1}{\log_2(M-1)}.$$
For $M=2$ the denominator vanishes and one uses the sharp binary form $H(S\mid Y)\le h_2(P_e)$ instead. In channel coding $S$ is the uniformly distributed message of entropy $\log_2 M$ and $Y$ is the received block, so Fano's inequality relates residual uncertainty to block error rate and seeds the converse rate bound.

## Binary case and tightness

For a binary message the bound reduces to $H(S\mid Y)\le h_2(P_e)$, which can be tight when the channel is symmetric and decisions are randomized optimally. At $P_e=1/4$ the bound is $h_2(1/4)=0.811278$ bits, and at $P_e=1/8$ it is $h_2(1/8)=0.543564$ bits. The logarithmic term $P_e\log_2(M-1)$ accounts for the remaining $M-1$ candidate messages on an error and grows with alphabet size.

## Derivation

Let $E=\mathbf 1\{\hat S(Y)\ne S\}$. Conditioning reduces entropy, so
$$H(S\mid Y)\le H(S,E\mid Y)=H(E\mid Y)+H(S\mid E,Y).$$
The binary error indicator satisfies $H(E\mid Y)\le h_2(P_e)$. When $E=1$, $S$ ranges over at most $M-1$ values given $Y$, so $H(S\mid E=1,Y)\le\log_2(M-1)$; when $E=0$ this entropy is zero. Weighting by $P_e$ gives
$$H(S\mid Y)\le h_2(P_e)+P_e\log_2(M-1)\le 1+P_e\log_2 M.$$

## Worked example

Take a four-valued message and an estimator with error probability $P_e=1/8$. Then the binary entropy term is
$$h_2(1/8)=-\tfrac18\log_2\tfrac18-\tfrac78\log_2\tfrac78=0.543564\text{ bits}.$$
The error branch also pays $P_e\log_2(M-1)=(1/8)\log_2 3=0.198119$ bits, so Fano's bound is $0.543564+0.198119=0.741683$ bits. For the converse direction suppose $H(S\mid Y)=2$ bits and $M=4$. Then $P_e\ge(2-1)/\log_2 3=0.630930$, so an error rate below about 0.631 is impossible at that residual entropy.

## Counterexample

Fano's inequality is an upper bound on entropy given error probability and can be loose. For a deterministic estimator with $P_e=0$ it gives $H(S\mid Y)\le 0$, which is tight. For $M=2$ and $P_e=0.5$ it gives $H(S\mid Y)\le 1$ bit, which is simply the trivial binary entropy bound and does not imply that every distribution with entropy below one is achievable by a 50 percent error estimator. Conversely the naive division formula $(H-1)/\log_2(M-1)$ is undefined at $M=2$ because $\log_2 1=0$.

### Common mistake

A common mistake is to apply the $M\ge 3$ lower-bound formula with $M=2$ and divide by zero, or to use $H(S)$ rather than $H(S\mid Y)$ in the converse. Another error is to forget that $P_e$ in the bound is the error probability of the estimator given $Y$ and not the prior probability of the most likely message.

## Related concepts

This lesson builds on conditioning, mutual information and the data-processing inequality and leads to the channel coding converse and source-channel separation.
