# Binary symmetric and binary erasure channels

The binary symmetric channel corrupts bits by random flips while the binary erasure channel either delivers a bit perfectly or marks it as erased. Their capacities have exact closed forms that reveal how the location of uncertainty affects reliable communication.

## Binary symmetric channel capacity

A binary symmetric channel with crossover probability $\epsilon\in[0,1]$ outputs the transmitted bit with probability $1-\epsilon$ and its complement with probability $\epsilon$. Its capacity in bits per use is
$$C_{\mathrm{BSC}}(\epsilon)=1-h_2(\epsilon),$$
attained by the uniform input distribution. The proof evaluates $I(X;Y)=H(Y)-H(Y\mid X)$: for any input, $H(Y\mid X)=h_2(\epsilon)$ is fixed and $H(Y)\le 1$ with equality when the output is uniform, which uniform input achieves. The capacity is zero at $\epsilon=1/2$ and approaches one as $\epsilon\to 0$ or $\epsilon\to1$.

## Binary erasure channel capacity

A binary erasure channel has input $\{0,1\}$ and output $\{0,1,e\}$ and erases the input symbol with probability $\epsilon$. Its capacity is
$$C_{\mathrm{BEC}}(\epsilon)=1-\epsilon\text{ bits per use}.$$
The uniform input gives output distribution $(1-\epsilon)/2$ on each of 0 and 1 and $\epsilon$ on the erasure symbol, giving capacity $1-\epsilon$. For the upper bound reveal the erasure positions to the receiver as genie side information; conditioned on the erasure pattern each unerased position carries at most one bit and each erased position carries no information, so the conditional mutual information is at most the expected number of unerased positions $(1-\epsilon)n$.

## Comparing erasure and error channels

Erasures are easier than errors because the receiver knows where uncertainty occurred. For the same parameter $\epsilon\in[0,1/2]$ the capacity gap is
$$C_{\mathrm{BEC}}(\epsilon)-C_{\mathrm{BSC}}(\epsilon)=(1-\epsilon)-(1-h_2(\epsilon))=h_2(\epsilon)-\epsilon\ge 0.$$
At $\epsilon=1/4$ the BEC delivers 0.75 bits per use while the BSC delivers 0.188722 bits per use, a gap of 0.561278 bits. At $\epsilon=1/2$ the BSC capacity is zero while the BEC still sends 0.5 bit per use.

## Derivation

For a binary symmetric channel with crossover $\epsilon$, $H(Y\mid X)=h_2(\epsilon)$ is independent of the input law, so $I(X;Y)=H(Y)-h_2(\epsilon)\le 1-h_2(\epsilon)$ because $H(Y)\le 1$. Uniform input makes $Y$ uniform and attains equality, giving $C_{\mathrm{BSC}}(\epsilon)=1-h_2(\epsilon)$. For the binary erasure channel, revealing the erasure positions bounds the information by $(1-\epsilon)n$ bits, and uniform input attains $C_{\mathrm{BEC}}(\epsilon)=1-\epsilon$; subtracting gives the gap $h_2(\epsilon)-\epsilon\ge 0$.

## Worked example

Take $\epsilon=1/4$. For the BSC the binary entropy is $h_2(1/4)=0.811278$ bits, so capacity is $1-0.811278=0.188722$ bits per use. For the BEC capacity is $1-1/4=0.75$ bits per use. The gap is $0.75-0.188722=0.561278$ bits. As a check, the BEC capacity formula at $\epsilon=1/2$ gives 0.5 bit per use while the BSC capacity at $\epsilon=1/2$ is $1-h_2(1/2)=0$, consistent with an output that becomes independent of the input when every bit is equally likely to flip.

## Counterexample

The BEC capacity is not $1-h_2(\epsilon)$. At $\epsilon=1/4$ that mistaken formula would give 0.188722 bits instead of the true 0.75 bits. The erasure channel has output entropy at most $h_2(\epsilon)+(1-\epsilon)$ and its erasure symbol is deterministic given the erasure event, so the uncertainty is concentrated in a known position rather than in undetectable flips.

### Common mistake

A common mistake is to treat erasures as errors and substitute $\epsilon$ into the BSC formula, or to apply the BEC formula to a channel where corrupted bits are not flagged. Another error is to believe capacity is negative for $\epsilon>1/2$ in the BSC; flipping the output labels reduces $\epsilon$ to $1-\epsilon$ and restores the same capacity $1-h_2(\epsilon)$.

## Related concepts

This lesson builds on discrete memoryless channels and leads to general channel capacity, symmetric channels and feedback invariance.
