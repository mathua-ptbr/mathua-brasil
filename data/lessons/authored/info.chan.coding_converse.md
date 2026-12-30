# Channel coding converse via Fano's inequality

The converse to the noisy-channel coding theorem shows that no code with rate above capacity can achieve vanishing error probability. Fano's inequality links the decoder error to residual uncertainty about the message and turns capacity into an unavoidable upper bound on rate.

## Fano converse and rate upper bound

Let a block code of length $n$ carry $M=2^{nR}$ equiprobable messages over a discrete memoryless channel of capacity $C$, and let $P_e=\Pr(\hat W\ne W)$ be the block error probability. Fano's inequality gives $H(W\mid Y^n)\le 1+P_e\log_2(M-1)\le 1+P_e nR$. On the other hand channel capacity bounds the information carried by $n$ uses:
$$I(W;Y^n)\le nC.$$
Combining $\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)$ yields
$$nR\le nC+1+P_e nR,\qquad R\le\frac{nC+1}{n(1-P_e)}=\frac{C+1/n}{1-P_e}.$$
If $P_e\to 0$ then $\limsup R\le C$.

## Weak and strong converse statements

The weak converse states that for any sequence of codes with rates $R_n$ and block error probabilities $P_{e,n}$, if $P_{e,n}\to 0$ then $\limsup R_n\le C$. Rearranging the Fano bound gives $R_n\le (C+1/n)/(1-P_{e,n})$, which approaches $C$ as $P_{e,n}\to 0$. The strong converse is sharper: for any $R>C$ the error probability satisfies $P_{e,n}\to 1$ as $n\to\infty$, so reliable communication is not merely impossible at rate above capacity but the decoder fails almost always in the limit. The converse applies to memoryless channels where capacity $C$ is the single-letter capacity.

## Equivocation and error tradeoff

Fano's inequality also bounds the posterior equivocation about the message by
$$H(W\mid Y^n)\le h_2(P_e)+P_e\log_2(M-1).$$
For small $P_e$ this is roughly $h_2(P_e)+P_e nR$, which is small when $P_e$ is small. At $P_e=0$ the bound is zero, meaning the decoder determines the message exactly. At $P_e=1/2$ for binary messages it equals one bit, the largest possible binary uncertainty. Thus residual entropy and decoding error cannot both be large arbitrarily; one trades against the other.

## Theorem

For a block code of length $n$ with $M=2^{nR}$ equiprobable messages over a discrete memoryless channel of capacity $C$, Fano's inequality gives $H(W\mid Y^n)\le 1+P_e nR$ and the capacity bound gives $I(W;Y^n)\le nC$. Since $\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)$,
$$nR\le nC+1+P_e nR,\qquad R\le\frac{nC+1}{n(1-P_e)}.$$
Letting $P_e\to0$ gives $\limsup R\le C$, and at $P_e=0$ the decoder determines the message exactly.

## Worked example

Take a channel with capacity $C=2$ bits per use, block length $n=5$ and block error probability $P_e=0.1$. The Fano bound gives
$$R\le\frac{5\cdot 2+1}{5(1-0.1)}=\frac{11}{4.5}=2.444444\text{ bits per use}.$$
For a code with $M=8$ messages and $P_e=1/8$, Fano's equivocation bound is
$$H(W\mid Y)\le h_2(1/8)+\tfrac18\log_2 7=0.543564+0.125(2.807355)=0.894483\text{ bits}.$$
Both numbers follow directly from Fano's inequality and show that finite block length adds an overhead term that disappears at rate $O(1/n)$.

## Counterexample

Fano's converse does not rule out codes that achieve zero error at finite block length below capacity, nor does it imply $R\le C$ exactly at finite $n$. For $P_e=0$ the bound is $R\le C+1/n$, which allows a small positive excess over $C$ at short blocks. The asymptotic statement requires $n\to\infty$ and, for the clean single-letter form, channels where $I(W;Y^n)\le nC$ holds with a fixed capacity per use.

### Common mistake

A common mistake is to omit the plus-one term in Fano's inequality and claim $R\le C$ for every finite block. Another error is to use the strong converse to say error is exactly one at every finite $n$ for $R>C$; it is a limit statement. Finally, applying the single-letter converse to channels with memory or feedback requires a capacity defined with the appropriate conditioning.

## Related concepts

This lesson builds on Fano's inequality and coding achievability and leads to feedback invariance, source-channel separation and error exponents.
