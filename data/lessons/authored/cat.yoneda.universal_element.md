# Elementos universais

Um elemento universal é um elemento de um funtor representável em um objeto que o representa. Ele empacota todo o isomorfismo natural entre o funtor e um funtor hom em um único elemento, generalizando a noção de flecha universal. Esta lição define elementos universais, conta-os para funtores representáveis em conjuntos e grupoides e explica como eles detectam isomorfismos naturais.

## Definição e notação

Seja $F:\mathcal{C}\to\mathbf{Set}$ um funtor. Um **elemento universal** de $F$ é um par $(c,u)$ formado por um objeto $c$ de $\mathcal{C}$ e um elemento $u\in F(c)$ tal que, para todo objeto $x$ e todo elemento $a\in F(x)$, existe um único morfismo $f:c\to x$ com $F(f)(u)=a$. Equivalentemente, a aplicação $\operatorname{Hom}(c,x)\to F(x)$ dada por $f\mapsto F(f)(u)$ é uma bijeção para todo $x$.

## Elementos universais de funtores representáveis

Um par $(c,u)$ é um elemento universal exatamente quando $F$ é representado por $c$ e $u$ corresponde à identidade $1_c$ sob a bijeção de Yoneda. Para o funtor $F(X)=X^m$ das $m$-uplas em conjuntos finitos e um objeto $A$ com $n$ elementos, $F(A)$ consiste em todas as $m$-uplas de elementos de $A$. Tal elemento é universal exatamente quando $n=m$ e a upla lista todos os $n$ elementos sem repetição, de modo que $F(A)$ contém $n!$ elementos universais quando $n=m$ e nenhum caso contrário.

## Elementos universais como isomorfismos

Para o funtor hom covariante $F=\operatorname{Hom}(A,-)$, um elemento $u\in F(B)=\operatorname{Hom}(A,B)$ é universal exatamente quando $u$ é um isomorfismo $A\to B$. De fato, a aplicação induzida $\operatorname{Hom}(B,X)\to\operatorname{Hom}(A,X)$ é a pré-composição com $u$, que é uma bijeção para todo $X$ exatamente quando $u$ é invertível. Assim, em conjuntos finitos, os elementos universais em $\operatorname{Hom}(A,B)$ são exatamente as bijeções de $A$ para $B$, totalizando $n!$ quando $|A|=|B|=n$ e 0 caso contrário.

## Elementos universais em grupoides

Em um grupoide conexo, todo morfismo entre dois objetos é um isomorfismo. Se um grupoide conexo tem $n$ objetos e exatamente $k$ isomorfismos entre quaisquer dois objetos, então todos os $k$ elementos de $\operatorname{Hom}(A,B)$ são isomorfismos e cada um é um elemento universal de $\operatorname{Hom}(A,-)$ situado em $\operatorname{Hom}(A,B)$. Logo, há $k$ tais elementos universais.

## Teorema e esboço de prova

**Proposição.** Um par $(c,u)$ com $u\in F(c)$ é um elemento universal de $F$ se e somente se a transformação natural induzida $\operatorname{Hom}(c,-)\Rightarrow F$ é um isomorfismo natural.

- Prova. Defina $\alpha_x:\operatorname{Hom}(c,x)\to F(x)$ por $\alpha_x(f)=F(f)(u)$. A funtorialidade de $F$ dá a naturalidade: para $g:x\to y$, $F(g)(\alpha_x(f))=F(g)(F(f)(u))=F(g\circ f)(u)=\alpha_y(g\circ f)$. Se $\alpha_x$ é uma bijeção para todo $x$, então $(c,u)$ satisfaz a propriedade universal por definição. Reciprocamente, se $(c,u)$ é universal, cada $\alpha_x$ é uma bijeção, logo $\alpha$ é um isomorfismo natural pelo critério componente a componente para isomorfismos naturais. Se $\alpha$ é um isomorfismo natural, então $(c,u)$ é universal porque a inversa em cada objeto fornece a fatoração única.

## Exemplo resolvido

Em $\mathbf{Set}$, seja $F(X)=X^3$ e seja $A$ um conjunto com 3 elementos. Então $F(A)=A^3$ tem $3^3=27$ elementos e exatamente $3!=6$ deles são elementos universais, pois são as uplas que listam todos os elementos de $A$ uma vez. Se $A$ tem 4 elementos, $F(A)$ tem 64 elementos e nenhum é universal, já que $4\ne3$. Em um grupoide conexo com 4 objetos e 2 isomorfismos entre cada par, há 2 elementos universais de $\operatorname{Hom}(A,-)$ em $\operatorname{Hom}(A,B)$ para $A,B$ fixados.

## Contraexemplo e erro comum

O funtor $F(X)=\mathcal{P}(X)$ em conjuntos finitos não tem elemento universal. Em um conjunto $A$ com $n$ elementos, $F(A)$ tem $2^n$ elementos, mas para qualquer $u\in\mathcal{P}(A)$ a aplicação induzida $\operatorname{Hom}(A,X)\to\mathcal{P}(X)$ assume valores apenas em subconjuntos cuja cardinalidade é no máximo a cardinalidade da imagem de $u$ e não pode atingir todos os subconjuntos de $X$ quando $X$ tem mais de $n$ elementos. Assim, nem todo elemento de um funtor com valores em conjuntos é universal.

### Erro comum

Um erro comum é pensar que todo elemento de $F(c)$ é um elemento universal. A universalidade exige que as aplicações induzidas entre conjuntos hom sejam bijeções para todos os objetos. Para um funtor representável, a bijeção de Yoneda identifica transformações naturais com todos os elementos de $F(c)$, mas apenas aqueles que correspondem a isomorfismos naturais são elementos universais.

## Conceitos relacionados

Esta lição se apoia em funtores representáveis e propriedades universais. Ela conduz ao lema de Yoneda, a adjunções via flechas universais e à categoria dos elementos.
