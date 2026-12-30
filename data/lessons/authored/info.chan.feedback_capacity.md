# Feedback invariance of memoryless channel capacity

With noiseless feedback the encoder sees past channel outputs and can adapt future inputs. For a discrete memoryless channel this adaptivity cannot increase the ordinary capacity, although feedback can simplify coding and improve variable-length error behavior.

## Feedback model and memoryless invariance

In a channel with feedback the input at time $i$ may depend on the message $W$ and all past outputs $Y^{i-1}$, so $X_i=f_i(W,Y^{i-1})$. The channel remains memoryless in the forward direction: $p(y_i\mid x_i,y^{i-1})=W(y_i\mid x_i)$. Feedback does not change the alphabet, the noise law or the physical number of channel uses. The capacity with feedback is the supremum of rates $\log_2 M/n$ for which vanishing block error is achievable under these causal encoder rules.

## Feedback cannot increase DMC capacity

Shannon's feedback theorem states that for a discrete memoryless channel the ordinary capacity and the feedback capacity coincide: $C_{\mathrm{fb}}=C$. For the upper bound expand the message information along the channel outputs:
$$\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)\le\sum_{i=1}^n I(W;Y_i\mid Y^{i-1})+1+P_e nR.$$
Because $X_i$ is a function of $(W,Y^{i-1})$ and the channel is memoryless, conditioned on $Y^{i-1}$ the pair $(W,X_i)$ has the same effect on $Y_i$ through $X_i$, so $I(W;Y_i\mid Y^{i-1})\le I(X_i;Y_i\mid Y^{i-1})\le C$. Summing and dividing by $n$ yields the same converse rate bound as without feedback.

## Feedback benefits in erasure channels

Feedback can simplify achievability schemes. Over a binary erasure channel with erasure probability $\epsilon$ the sender can retransmit erased symbols until they arrive, giving an ARQ scheme with zero error in variable length. The number of transmissions for one symbol is geometric with success probability $1-\epsilon$, so expected uses per delivered symbol is $1/(1-\epsilon)$. Throughput measured in delivered bits per used channel time is $1-\epsilon=C_{\mathrm{BEC}}$, matching the feedback-invariant capacity. Feedback can also enlarge zero-error or variable-length capabilities without changing ordinary capacity.

## Theorem

For every discrete memoryless channel, feedback does not increase capacity: $C_{\mathrm{fb}}=C$. For an upper bound expand the message information along the outputs:
$$H(W)=I(W;Y^n)+H(W\mid Y^n)\le\sum_{i=1}^n I(W;Y_i\mid Y^{i-1})+1+P_e nR.$$
Because $X_i$ is a function of $(W,Y^{i-1})$ and the channel is memoryless, $I(W;Y_i\mid Y^{i-1})\le I(X_i;Y_i\mid Y^{i-1})\le C$, so $R\le (nC+1)/(n(1-P_e))$. The no-feedback achievability argument applies unchanged, so the two capacities coincide.

## Worked example

Take a BEC with erasure probability $\epsilon=1/4$. Its capacity with or without feedback is $C_{\mathrm{fb}}=1-1/4=0.75$ bits per use. With a simple retransmission rule over the feedback channel the expected number of uses per delivered bit is $1/(1-\epsilon)=1/(3/4)=4/3=1.333333$, whose inverse is 0.75 bits per use. For a BSC with crossover $1/4$ the feedback capacity is still $1-h_2(1/4)=0.188722$ bits per use, exactly the value without feedback. Feedback changes coding convenience but not these numbers.

## Counterexample

Feedback does not increase ordinary capacity, but it can change zero-error or finite-length performance. Over a BEC with any $\epsilon>0$, fixed-length codes have positive probability of at least one erasure and hence cannot achieve zero error at finite block length. With noiseless feedback a retransmission scheme achieves zero error after a random finite number of uses with probability one and finite expectation. Thus saying feedback is useless is too strong, while saying it raises capacity is false.

### Common mistake

A common mistake is to allow the encoder to choose inputs based on the current noise realization rather than only past outputs, which would require noncausal state information at the transmitter and can increase capacity. Another error is to confuse expected variable-length throughput with fixed-length capacity; capacity is defined with fixed block length and vanishing average error.

## Related concepts

This lesson builds on channel coding converse and BEC models and connects to ARQ protocols and source-channel separation.
