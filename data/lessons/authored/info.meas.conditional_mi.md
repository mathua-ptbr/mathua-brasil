# Conditional mutual information and chain rule

Conditional mutual information measures the information shared by two variables after a third variable is fixed. It is the key quantity in the chain rule for mutual information and in the Markov condition for the data-processing inequality.

## Conditional mutual information definition

For discrete variables with $p(z)>0$ define
$$I(X;Y\mid Z)=\sum_{x,y,z}p(x,y,z)\log_2\frac{p(x,y\mid z)}{p(x\mid z)p(y\mid z)}.$$
For each fixed $z$ this is an ordinary mutual information between the conditional laws, so $I(X;Y\mid Z)=\sum_z p(z) I(X;Y\mid Z=z)\ge 0$. It also equals $H(X\mid Z)-H(X\mid Y,Z)$ and $H(Y\mid Z)-H(Y\mid X,Z)$. Conditioned on an event with zero probability the expression is not defined in elementary form and is handled by regular conditional distributions.

## Symmetry and entropy expansion

Expanding the definition shows $I(X;Y\mid Z)=I(Y;X\mid Z)$. Using the chain rule twice gives the symmetric entropy form
$$I(X;Y\mid Z)=H(X\mid Z)+H(Y\mid Z)-H(X,Y\mid Z).$$
Adding and subtracting $H(Z)$ converts this into the joint entropy expansion
$$I(X;Y\mid Z)=H(X,Z)+H(Y,Z)-H(X,Y,Z)-H(Z).$$
All four entropy terms are finite for finite alphabets, so the value is determined by any consistent set of entropy evaluations.

## Chain rules and Markov consequences

The mutual-information chain rule is $I(X;Y,Z)=I(X;Y)+I(X;Z\mid Y)$ and symmetrically $I(X;Y,Z)=I(X;Z)+I(X;Y\mid Z)$. If $X$ and $Z$ are conditionally independent given $Y$, written $X-Y-Z$ in Markov order, then $I(X;Z\mid Y)=0$ and $I(X;Z)\le I(X;Y)$. Conditional information can be larger or smaller than the unconditional value; conditioning on a variable that mixes two independent signals can expose dependence that was previously hidden.

## Derivation

Write the conditional ratio as $p(x,y\mid z)/(p(x\mid z)p(y\mid z))=p(x,y,z)p(z)/(p(x,z)p(y,z))$ and take the expectation against $p(x,y,z)$. The logarithms cancel the normalizing terms and regroup into entropy terms, giving
$$I(X;Y\mid Z)=H(X,Z)+H(Y,Z)-H(X,Y,Z)-H(Z).$$
Equivalently $H(X\mid Z)-H(X\mid Y,Z)=[H(X,Z)-H(Z)]-[H(X,Y,Z)-H(Y,Z)]$, which is the same expansion. Symmetry of the logarithm in $x$ and $y$ gives $I(X;Y\mid Z)=I(Y;X\mid Z)$.

## Worked example

Let $X$ and $Y$ be independent fair bits and let $Z=X\oplus Y$ be their parity. Then $H(X\mid Z)=1$ bit and $H(X\mid Y,Z)=0$ bits because $X=Y\oplus Z$ is determined by $Y$ and $Z$. Hence
$$I(X;Y\mid Z)=H(X\mid Z)-H(X\mid Y,Z)=1-0=1\text{ bit}.$$
In contrast $X$ and $Y$ are independent, so $I(X;Y)=0$. The same result follows from the symmetric form: $H(X\mid Z)+H(Y\mid Z)-H(X,Y\mid Z)=1+1-1=1$ bit. This example also shows that conditioning can turn zero mutual information into one full bit.

## Counterexample

Conditioning does not always reduce mutual information. The parity construction above has $I(X;Y)=0$ but $I(X;Y\mid Z)=1$ bit, refuting the claim $I(X;Y\mid Z)\le I(X;Y)$. The data-processing inequality applies only under the direction of a Markov chain and not to arbitrary conditioning.

### Common mistake

A common mistake is to treat $I(X;Y\mid Z)$ as $I(X;Y)-I(X;Z)$ or as a nonpositive adjustment to $I(X;Y)$. The definition is an expectation of conditional mutual informations and must be computed from conditional or entropy joint terms with all three variables accounted for.

## Related concepts

This lesson builds on mutual information and the chain rules and prepares the data-processing inequality, Fano's inequality and channel coding converses.
