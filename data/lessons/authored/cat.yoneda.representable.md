# Functores representáveis

Um functor é representável quando é naturalmente isomorfo a um functor hom. O objeto que representa codifica o functor completamente, e o lema de Yoneda diz que as transformações naturais a partir de um functor representável são apenas elementos do functor alvo no objeto que representa. Esta aula define functores representáveis, conta suas cardinalidades totais e os isomorfismos naturais entre eles, e prova a unicidade dos objetos que representam.

## Definição e notação

Um functor covariante $F:\mathcal{C}\to\mathbf{Set}$ é **representável** se existe um objeto $c$ de $\mathcal{C}$ e um isomorfismo natural $\operatorname{Hom}(c,-)\cong F$. O objeto $c$ é um **objeto que representa** $F$. Contravariantemente, $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ é representável se $F\cong\operatorname{Hom}(-,c)$ para algum $c$.

## Functores representáveis e objetos que representam

Um functor representável herda o padrão de cardinalidade de um functor hom. Em uma categoria finita com $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos do objeto que representa para cada outro objeto, o functor representável tem $k+(n-1)m$ elementos em todos os objetos, exatamente como o functor hom correspondente. A representabilidade é uma condição estrutural: o functor é determinado pelos hom-conjuntos a partir de um único objeto.

## Yoneda conta transformações naturais

O lema de Yoneda fornece uma bijeção entre as transformações naturais $\operatorname{Hom}(A,-)\Rightarrow F$ e os elementos de $F(A)$. Se $F(X)=X^k$ é o functor produto cartesiano $k$-uplicado sobre conjuntos finitos e $A$ tem $n$ elementos, então $F(A)$ tem $n^k$ elementos, logo há $n^k$ transformações naturais de $\operatorname{Hom}(A,-)$ para $F$. Observe que a contagem não exige que $F$ seja representável; Yoneda calcula transformações a partir de um functor representável para qualquer functor.

## Unicidade dos objetos que representam

Se $F$ é representado tanto por $A$ quanto por $B$, então $\operatorname{Hom}(A,-)$ e $\operatorname{Hom}(B,-)$ são naturalmente isomorfos. Por Yoneda, os isomorfismos naturais entre esses functores correspondem a bijeções $B\to A$, logo um objeto que representa é único a menos de isomorfismo. Em conjuntos finitos, um conjunto de $n$ elementos e um conjunto de $m$ elementos representam o mesmo functor apenas quando $n=m$, e nesse caso há $n!$ isomorfismos naturais entre os dois representáveis.

## Teorema e esboço de prova

**Teorema.** Se um objeto $c$ representa um functor $F:\mathcal{C}\to\mathbf{Set}$, então, para todo objeto $x$, a avaliação na identidade $1_c$ fornece uma bijeção $\operatorname{Nat}(\operatorname{Hom}(c,-),F)\to F(c)$ e, portanto, $c$ é único a menos de isomorfismo entre os objetos que representam.

- Prova. Este é o lema de Yoneda no caso representável. Dada uma transformação natural $\alpha:\operatorname{Hom}(c,-)\Rightarrow F$, envie-a para $\alpha_c(1_c)\in F(c)$. Dado um elemento $u\in F(c)$, defina $\alpha_x(f)=F(f)(u)$ para $f:c\to x$. A naturalidade da família resultante decorre da funtorialidade de $F$, e as duas construções são inversas porque $\alpha_x(f)=\alpha_x(f\circ1_c)=F(f)(\alpha_c(1_c))$ por naturalidade. Se $A$ e $B$ representam ambos $F$, então $\operatorname{Hom}(A,-)\cong F\cong\operatorname{Hom}(B,-)$ e Yoneda identifica esse isomorfismo natural com uma bijeção $B\to A$, logo $A$ e $B$ são isomorfos.

## Exemplo resolvido

Em conjuntos finitos, seja $F(X)=X^3$ o functor produto cartesiano triplo e seja $A$ um conjunto de 4 elementos. Há $4^3=64$ transformações naturais de $\operatorname{Hom}(A,-)$ para $F$. Se uma categoria finita tem 5 objetos, 3 endomorfismos em cada objeto e 2 morfismos do seu objeto que representa para cada outro objeto, o functor representado tem $3+4\cdot2=11$ elementos em todos os objetos. Os isomorfismos naturais entre $\operatorname{Hom}(A,-)$ e $\operatorname{Hom}(B,-)$ são $3!=6$ quando ambos os conjuntos têm tamanho 3 e 0 caso contrário.

## Contraexemplo e erro comum

O functor constante com valor o conjunto vazio sobre $\mathbf{Set}$ não é representável: um objeto que representa $A$ exigiria que $\operatorname{Hom}(A,X)$ fosse vazio para todo $X$, incluindo $X=A$, onde $\operatorname{Hom}(A,A)$ contém $1_A$. De modo mais geral, functores representáveis preservam limites, o que exclui muitos functores. Por exemplo, o functor $X\mapsto X\sqcup X$ sobre conjuntos finitos não preserva o objeto terminal, pois $\{*\}\sqcup\{*\}$ tem dois elementos enquanto o objeto terminal tem um, logo não é representável.

### Erro comum

Um erro comum é pensar que todo functor com valores em conjuntos é representável. A representabilidade é uma condição forte, ligada a elementos universais e à preservação de limites. Por exemplo, o functor conjunto das partes sobre conjuntos finitos tem $2^n$ elementos em um conjunto de $n$ elementos, enquanto um functor representável sobre conjuntos finitos tem $n^k$ elementos em um conjunto de $n$ elementos para um $k$ fixo, e $2^n$ não é dessa forma para $n\ge1$.

## Conceitos relacionados

Esta aula se apoia em functores hom e isomorfismos naturais. Ela conduz a elementos universais, ao lema de Yoneda, ao mergulho de Yoneda e à unicidade de objetos definidos por propriedades universais.
