# Series, parallel and feedback LTI interconnections

Block diagrams compose LTI subsystems into larger systems through series, parallel and feedback connections. Each interconnection has an algebraic rule in the transfer-function domain. Feedback introduces a denominator that depends on the loop gain and can reshape poles, bandwidth and disturbance response.

## Definition

Let LTI blocks have transfer functions $G_i(s)$ under zero initial conditions. A series connection $G_2$ after $G_1$ has transfer function $G_1G_2$. A parallel connection with outputs added has transfer function $G_1+G_2$. In a negative unity-feedback loop with forward path $G$ and feedback path $H$, the error is $e=r-Hy$ and the output is $y=Ge$, giving closed-loop transfer function $T=G/(1+GH)$ provided $1+GH$ is not identically zero. The sensitivity transfer function is $S=1/(1+GH)$.

## Series and parallel rules

Series connection multiplies gains: an input of amplitude $C$ through $H_1$ then $H_2$ produces $CH_1H_2$. Parallel connection adds the outputs of blocks driven by the same input, giving $C(H_1+H_2)$. These rules hold for LTI blocks because convolution and transfer-function multiplication are associative and distributive. Signs of individual gains are carried through the algebra.

## Negative feedback closed loop

In a negative-feedback loop the feedback signal is subtracted from the reference, which yields $T=G/(1+GH)$. When $GH$ is large and positive, $T$ approaches $1/H$ rather than growing with $G$. A disturbance entering at the plant input passes to the output through $G/(1+GH)$, which shows how feedback attenuates disturbances while preserving the reference gain near unity.

## Cancellation and well-posedness

The feedback formula requires the denominator $1+GH$ to be nonzero at the frequency or operating point of interest. At a frequency where $GH=-1$ the loop has a pole on the imaginary axis or at the origin of the loop equation, and the closed-loop gain is undefined. Algebraic cancellation of a pole-zero pair between $G$ and $H$ is valid for input-output transfer functions only when internal stability is checked separately.

## Derivation

For series connection, feed the output of the first block into the second: $Y_1=G_1U$ and $Y=G_2Y_1=G_2G_1U$. For parallel connection, add the branch outputs $Y=G_1U+G_2U=(G_1+G_2)U$. For negative feedback, write $E=R-HY$ and $Y=GE$. Substitute the first equation into the second to get $Y=G(R-HY)$, so $Y(1+GH)=GR$ and $T=Y/R=G/(1+GH)$.

## Worked example

Series blocks with gains $H_1=3$ and $H_2=-4$ driven by input 5 give output $5\times3\times(-4)=-60$. Parallel blocks with gains $H_1=7$ and $H_2=-2$ driven by input 4 give $4(7-2)=20$. A negative-feedback loop with $G=20$ and $H=3$ has closed-loop gain $20/(1+60)=20/61\approx0.33$.

## Counterexample

It is tempting to apply the series rule to a feedback loop by multiplying $G$ and $H$. For $G=20$ and $H=3$ the product is 60, whereas the actual closed-loop gain is $20/61\approx0.328$. Feedback does not place the blocks in series; the return path subtracts a fraction of the output from the input and changes the denominator.

### Common mistake

The most frequent errors are using $1-GH$ instead of $1+GH$ for negative feedback, forgetting the sign of a negative block gain and applying the parallel sum to blocks that actually share a feedback path. Also check that the summing junction is well posed: an algebraic loop with zero delay and loop gain one has no finite solution.

## Related concepts

This lesson builds on Linearity, time invariance and memory. It prepares Closed-loop feedback, sensitivity and disturbance rejection, Routh-Hurwitz algebraic stability criterion and Evans root-locus rules and asymptotes.
