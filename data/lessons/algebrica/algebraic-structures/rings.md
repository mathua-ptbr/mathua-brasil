# Anéis


## Definição

Um anel é uma estrutura algébrica que estende a noção de grupo ao introduzir uma segunda operação binária. O conceito surge da observação de que vários objetos fundamentais, como os números inteiros, os polinômios com coeficientes reais e as matrizes quadradas de uma dada ordem, compartilham um padrão comum. Eles admitem tanto uma adição quanto uma multiplicação, as duas operações interagem de maneira previsível e, ainda assim, a multiplicação não precisa ser comutativa nem precisa admitir inversos. Um anel é um conjunto \(R\) junto com duas operações binárias \(+\) e \(\cdot\) (adição e multiplicação), satisfazendo os seguintes axiomas:

- \((R, +)\) é um grupo abeliano. Em particular, existe um elemento \(0 \in R\) tal que \(a + 0 = a\) para todo \(a \in R\), e para cada \(a \in R\) existe \(-a \in R\) com \(a + (-a) = 0\).
- Associatividade da multiplicação: para todos \(a, b, c \in R\), tem-se \((a \cdot b) \cdot c = a \cdot (b \cdot c)\).
- Distributividade: para todos \(a, b, c \in R\), tem-se \(a \cdot (b + c) = a \cdot b + a \cdot c\) e \((a + b) \cdot c = a \cdot c + b \cdot c\).

Um anel \((R, +, \cdot)\) é chamado de comutativo se \(a \cdot b = b \cdot a\) para todos \(a, b \in R\). Ele é chamado de anel com unidade, ou anel unitário, se existe um elemento identidade multiplicativo \(1 \in R\) tal que \(1 \cdot a = a \cdot 1 = a\) para todo \(a \in R\).

## Propriedades

Várias consequências decorrem diretamente dos axiomas. Para qualquer \(a \in R\), a multiplicação pelo elemento neutro aditivo satisfaz \(a \cdot 0 = 0 \cdot a = 0\). Isso é uma consequência da distributividade. Escreve-se:

\[a \cdot 0 = a \cdot (0 + 0) = a \cdot 0 + a \cdot 0\]

e então cancela-se \(a \cdot 0\) de ambos os lados usando a estrutura de grupo de \((R, +)\). De modo análogo, para todos \(a, b \in R\) tem-se a seguinte identidade:

\[
(-a) \cdot b = a \cdot (-b) = -(a \cdot b)
\]

Em particular, \((-1) \cdot a = -a\) sempre que \(R\) possui unidade. Essas regras de sinais valem em qualquer anel.

+ Um elemento não nulo \(a \in R\) é chamado de divisor de zero se existe um elemento não nulo \(b \in R\) tal que \(a \cdot b = 0\) ou \(b \cdot a = 0\).

+ Os divisores de zero são uma característica que distingue os anéis dos corpos: em um corpo, nenhum elemento não nulo pode ser divisor de zero.

+ Um anel comutativo com unidade que não contém divisores de zero é chamado de domínio de integridade.

## Hierarquia algébrica

Um grupo é a mais elementar dessas estruturas. Ele consiste em um conjunto equipado com uma única operação binária que satisfaz fechamento, associatividade, existência de um elemento neutro e existência de inversos.

Um anel estende esse arcabouço ao introduzir uma segunda operação, a multiplicação, exigida associativa e distributiva em relação à adição, mas não necessariamente comutativa e sem exigir que admita inversos.

Quando a exigência adicional de que todo elemento não nulo possua um inverso multiplicativo é imposta a um anel comutativo com unidade, a estrutura torna-se um corpo. As três estruturas formam, assim, uma cadeia de rigidez crescente:

- Um grupo carrega uma operação com inversos.
- Um anel carrega duas operações, com inversos garantidos apenas para a adição.
- Um corpo carrega duas operações, com inversos garantidos tanto para a adição quanto para todos os elementos não nulos sob multiplicação.

> Os números inteiros \(\mathbb{Z}\) são o exemplo mais natural de um anel que não é um corpo: todo inteiro possui inverso aditivo, mas \(2^{-1}\) não pertence a \(\mathbb{Z}.\) Os números racionais \(\mathbb{Q}\), por contraste, formam um corpo.

## Exemplos

O conjunto \(\mathbb{Z}\) dos números inteiros, equipado com a adição e a multiplicação usuais, é o exemplo mais simples de um anel comutativo com unidade. O elemento neutro aditivo é 0, o elemento identidade multiplicativo é 1, e todo inteiro possui inverso aditivo. Os inteiros formam um domínio de integridade, pois o produto de dois inteiros não nulos é sempre não nulo.

O conjunto dos polinômios com coeficientes reais, denotado por \(\mathbb{R}[x]\), forma um anel comutativo com unidade sob a adição e a multiplicação usuais de polinômios. O elemento neutro aditivo é o polinômio nulo, e o elemento identidade multiplicativo é o polinômio constante 1. Esse anel também é um domínio de integridade.


Seja \(n\) um inteiro positivo. O conjunto \(\mathbb{Z}/n\mathbb{Z} = \{0, 1, \ldots, n-1\}\), equipado com a adição e a multiplicação módulo \(n\), forma um anel comutativo com unidade. Por exemplo, em \(\mathbb{Z}/6\mathbb{Z}\) tem-se \(2 \cdot 3 = 0\), logo 2 e 3 são divisores de zero e \(\mathbb{Z}/6\mathbb{Z}\) não é um domínio de integridade. Quando \(n\) é primo, entretanto, \(\mathbb{Z}/n\mathbb{Z}\) não contém divisores de zero e é, de fato, um corpo.

Seja \(F\) um corpo e seja \(n\) um inteiro positivo. O conjunto \(\mathrm{M}\_n(F)\) de todas as matrizes \(n \times n\) com entradas em \(F\) forma um anel sob a adição e a multiplicação de matrizes. O elemento neutro aditivo é a matriz nula, e o elemento identidade multiplicativo é a matriz identidade \(I_n\). Para \(n \geq 2\), esse anel não é comutativo, pois a multiplicação de matrizes não comuta em geral, e contém divisores de zero.

## Subanéis

Um subconjunto \(S\) de um anel \(R\) é chamado de subanel se \(S\) é ele próprio um anel sob as operações herdadas de \(R\). Um subconjunto não vazio \(S \subseteq R\) é um subanel de \(R\) se, e somente se, é fechado sob subtração e sob multiplicação, isto é, para todos \(a, b \in S\) tem-se \(a - b \in S\) e \(a \cdot b \in S\). O fechamento sob subtração é equivalente a exigir que \(S\) seja um subgrupo de \((R, +)\), e o fechamento sob multiplicação então garante que a segunda operação também esteja bem definida em \(S\). Todo anel \(R\) contém pelo menos dois subanéis:

+ o subanel trivial \(\{0\}\)
+ o próprio \(R\).

Qualquer subanel diferente de \(R\) é chamado de subanel próprio.

Como exemplo, o conjunto dos inteiros pares \(2\mathbb{Z} = \{\ldots, -4, -2, 0, 2, 4, \ldots\}\) é um subanel de \((\mathbb{Z}, +, \cdot)\). Para quaisquer dois inteiros pares \(a = 2m\) e \(b = 2k\), tem-se \(a - b = 2(m-k) \in 2\mathbb{Z}\) e \(a \cdot b = 4mk \in 2\mathbb{Z}\), logo ambas as condições são satisfeitas. Observe que \(2\mathbb{Z}\) não contém o elemento identidade multiplicativo 1 de \(\mathbb{Z}\), o que ilustra que um subanel de um anel unitário não precisa ser ele próprio unitário.

## Ideais

Os ideais são os subconjuntos que permitem a construção de anéis quocientes, desempenhando um papel análogo ao dos subgrupos normais na teoria dos grupos. Um subconjunto não vazio \(I \subseteq R\)
é chamado de ideal à esquerda de \(R\) se é fechado sob adição e sob multiplicação à esquerda por elementos de \(R\), isto é, para todos \(a \in I\) e \(r \in R\)
tem-se \(r \cdot a \in I\). Um ideal à direita é definido de modo análogo com a multiplicação à direita. Um subconjunto que é simultaneamente um ideal à esquerda e à direita é chamado de
ideal bilateral, ou simplesmente ideal.

O conjunto \(n\mathbb{Z}\) de todos os múltiplos de um inteiro fixado \(n\) é um ideal de
\(\mathbb{Z}\): para qualquer \(a = nk \in n\mathbb{Z}\) e qualquer \(r \in \mathbb{Z}\)
tem-se:

\[r \cdot a = n(rk) \in n\mathbb{Z}\]

> Os ideais são precisamente os núcleos dos homomorfismos de anéis, um fato que os torna a ferramenta natural para construir anéis quocientes e estudar a estrutura dos anéis por meio de suas imagens homomorfas.

## Homomorfismos e isomorfismos de anéis

Um homomorfismo de anéis é uma função entre dois anéis que preserva ambas as operações. Dados dois anéis \((R, +, \cdot)\) e \((S, \oplus, \odot)\), uma função \(\varphi : R \to S\) é um homomorfismo de anéis se, para todos \(a, b \in R\):

\[\varphi(a + b) = \varphi(a) \oplus \varphi(b)\]
\[\varphi(a \cdot b) = \varphi(a) \odot \varphi(b)\]

A primeira condição exige que \(\varphi\) seja um homomorfismo de grupos entre os grupos aditivos, e a segunda que ele preserve a multiplicação. Como consequência, \(\varphi\) leva o elemento neutro aditivo de \(R\) no elemento neutro aditivo de \(S\). Se ambos os anéis são unitários, costuma-se exigir adicionalmente que \(\varphi(1_R) = 1_S\). O núcleo e a imagem de um homomorfismo de anéis \(\varphi : R \to S\) são definidos como no caso dos grupos:

\[
\ker(\varphi) = \{a \in R : \varphi(a) = 0_S\} \]
\[ \qquad \mathrm{im}(\varphi) = \{\varphi(a) : a \in R\}\]

O núcleo é sempre um ideal de \(R\), e a imagem é sempre um subanel de \(S\). Um homomorfismo é injetor se, e somente se, seu núcleo contém apenas o elemento neutro aditivo de \(R.\)


Um homomorfismo de anéis que é injetor e sobrejetor é chamado de isomorfismo de anéis. Dois anéis são isomorfos, escrito \(R \cong S\), se existe um isomorfismo entre eles. Anéis isomorfos são estruturalmente idênticos e compartilham todas as propriedades intrínsecas à sua estrutura de anel.

Como exemplo, considere a aplicação \(\varphi : \mathbb{Z} \to \mathbb{Z}/n\mathbb{Z}\) definida por \(\varphi(a) = a \bmod n\). Essa aplicação preserva a adição e a multiplicação, pois \((a + b) \bmod n = (a \bmod n) + (b \bmod n)\) e de modo análogo para a multiplicação. Ela é, portanto, um homomorfismo de anéis, e seu núcleo é precisamente \(n\mathbb{Z}\), o ideal dos múltiplos de \(n\).
