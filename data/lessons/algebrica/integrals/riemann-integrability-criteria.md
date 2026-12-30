# Critérios de Integrabilidade de Riemann


## Introdução

A integral de Riemann é construída para medir a área líquida sob uma função limitada em um intervalo fechado, aproximando-a por retângulos. O ponto sutil não é calcular a integral uma vez que ela exista, mas decidir quando o processo de limite está bem definido. Esta página reúne os critérios mais úteis para a integrabilidade de Riemann, em uma forma fácil de aplicar quando você encontra uma função que não é obviamente contínua.

> Se você quiser primeiro a definição e as propriedades básicas da integral definida, veja: Integrais Definidas.

## Partições, somas superiores, somas inferiores

Seja \( f:[a,b]\to\mathbb{R} \) limitada. Uma partição \( P \) de \( [a,b] \) é uma coleção finita de pontos

\[P=\{x_0,x_1,\dots,x_n\}\]
\[a=x_0<x_1<\cdots<x_n=b\]

Em cada subintervalo \( [x_{i-1},x_i] \) registramos o quão alto e o quão baixo a função pode chegar. Como \( f \) é limitada, ambas as quantidades estão bem definidas:

\[M_i=\sup_{x\in[x_{i-1},x_i]} f(x)\]
\[m_i=\inf_{x\in[x_{i-1},x_i]} f(x)\]

+ \( M_i \) é o menor limitante superior de \( f \) nesse subintervalo (o menor valor que ainda é pelo menos tão grande quanto todo valor \( f \) assume ali).
+ \( m_i \) é o maior limitante inferior (o maior valor que ainda não é maior do que qualquer valor \( f \) assume ali).

![Img. 1](svg/riemann-integrability-criteria-1.svg)

O diagrama acima mostra a soma inferior: cada retângulo é construído usando o ínfimo de \( f \) em seu subintervalo, de modo que todo retângulo fica inteiramente abaixo da curva. Nenhuma parte de qualquer retângulo ultrapassa a curva por cima. O diagrama abaixo mostra a soma superior: aqui cada retângulo usa o supremo, de modo que os retângulos ultrapassam a curva e cobrem mais área do que realmente existe. A área verdadeira sob a curva está em algum lugar entre as duas.

![Img. 2](svg/riemann-integrability-criteria-2.svg)

À medida que a partição se torna mais fina e os subintervalos encolhem, os retângulos em ambas as somas ficam mais estreitos e mais numerosos, e as duas aproximações são forçadas a se aproximar cada vez mais.


Quando \( f \) é contínua, esses valores coincidem com o máximo e o mínimo reais no subintervalo. Para uma função limitada geral, usam-se o supremo e o ínfimo porque um máximo ou mínimo pode não ser atingido. Usando \( M_i \) e \( m_i \), definimos as somas superior e inferior de Darboux:

\[U(f,P)=\sum_{i=1}^n M_i(x_i-x_{i-1})\]
\[L(f,P)=\sum_{i=1}^n m_i(x_i-x_{i-1})\]

Dois fatos mantêm toda a construção coerente. Primeiro, tornar uma partição mais fina, acrescentando pontos a ela, só pode empurrar as somas superiores para baixo e as somas inferiores para cima. Segundo, não importa qual partição você escolha, a soma inferior nunca excede a soma superior:

\[
L(f,P) \leq U(f,P)
\]

Juntos, esses fatos significam que, à medida que as partições se tornam mais finas, as somas superior e inferior são comprimidas uma em direção à outra. Quando elas se encontram em um limite comum, a função é integrável e esse limite é a integral.

## O critério de Darboux

Antes de enunciar o critério, é útil fixar dois números que resumem de uma só vez todas as possíveis somas superiores e inferiores. Defina as integrais superior e inferior como:

\[U(f)=\inf_{P} U(f,P)\]
\[L(f)=\sup_{P} L(f,P)\]

onde o ínfimo e o supremo percorrem todas as partições \( P \) de \( [a,b] \). Em termos simples:

+ \( U(f) \) é o menor valor ao qual as somas superiores podem ser empurradas, escolhendo partições cada vez mais finas.
+ \( L(f) \) é o maior valor ao qual as somas inferiores podem ser empurradas.

Pode-se mostrar que \( L(f) \leq U(f) \) sempre vale, independentemente da função.


Uma função limitada \( f \) é integrável à Riemann em \( [a,b] \) se e somente se esses dois números coincidem:

\[
U(f) = L(f)
\]

Nesse caso, seu valor comum é a integral:

\[
\int_a^b f(x)\,dx = U(f) = L(f)
\]

Isso é elegante como definição, mas na prática é difícil calcular \( U(f) \) e \( L(f) \) diretamente. A formulação equivalente a seguir é muito mais útil quando você realmente quer provar a integrabilidade: uma função limitada \( f \) é integrável à Riemann em \( [a,b] \) se e somente se, para todo \( \varepsilon > 0 \), existe uma partição \( P \) tal que

\[
U(f,P) - L(f,P) < \varepsilon
\]

![Img. 3](svg/riemann-integrability-criteria-3.svg)

A diferença fica clara observando os dois diagramas. Com uma partição grosseira, cada retângulo é largo o suficiente para deixar uma lacuna perceptível entre os limitantes superior e inferior. Estreitar os subintervalos força ambas as somas a acompanhar a curva mais de perto, e o espaço entre elas encolhe na mesma proporção.

![Img. 4](svg/riemann-integrability-criteria-4.svg)

Em outras palavras, você sempre pode encontrar uma partição que force as somas superior e inferior a ficarem tão próximas quanto você quiser. Este é o critério a que se recorrer quando você quer provar a integrabilidade comprimindo as duas somas uma em direção à outra.


Em cada subintervalo \( [x_{i-1},x_i] \), a diferença \( M_i - m_i \) representa a amplitude dos valores assumidos por \( f \) nessa porção do intervalo, isto é, sua oscilação nesse segmento. Um cálculo direto mostra então que:

\[
U(f,P) - L(f,P) = \sum_{i=1}^n (M_i - m_i)(x_i - x_{i-1})
\]

Esta é a ideia central. Uma função é integrável se pudermos dividir o intervalo em pedaços suficientemente pequenos de modo que a variação da função em cada pedaço contribua apenas com um erro desprezível para a soma total. Se, ao contrário, a função continua oscilando de forma incontrolável em todo subintervalo, por mais fina que seja a partição, então essa condição não pode ser satisfeita, e a função não é integrável no sentido de Riemann.

> Uma vez que se sabe que uma função é integrável à Riemann, o Teorema Fundamental do Cálculo fornece a principal ferramenta para calculá-la.

## Condições suficientes comuns

O critério de Darboux é a base, mas na prática a maioria das funções que você encontra se enquadra em uma de três categorias que garantem a integrabilidade sem qualquer cálculo direto de somas. Uma função \( f \) em \( [a,b] \) é integrável à Riemann se satisfizer qualquer uma das seguintes condições.

+ Se \( f \) é contínua em \( [a,b] \), a integrabilidade decorre da continuidade uniforme: em um intervalo fechado e limitado, a continuidade força a oscilação \( M_i - m_i \) a ser uniformemente pequena em todo subintervalo suficientemente curto, que é exatamente o que o critério de Darboux exige.

+ Se \( f \) é monótona em \( [a,b] \), a oscilação em cada subintervalo se reduz a uma diferença de valores nos extremos. Essas diferenças se cancelam em cascata quando somadas ao longo da partição, e o total \( U(f,P) - L(f,P) \) pode ser tornado pequeno simplesmente tomando a malha suficientemente fina.

+ Se \( f \) é limitada e tem apenas um número finito de descontinuidades, cada uma pode ser envolvida em um subintervalo de comprimento arbitrariamente pequeno, enquanto a função permanece contínua e bem comportada em todo o resto.

> Essas três condições são independentes: uma função pode ser monótona sem ser contínua, e pode ter um número finito de descontinuidades sem ser monótona. O que elas têm em comum é que nenhuma delas permite que as descontinuidades se acumulem densamente, e essa é a chave.


## O critério do conjunto de descontinuidades

Uma função limitada \( f:[a,b]\to\mathbb{R} \) é integrável à Riemann se e somente se seu conjunto de descontinuidades tem medida de Lebesgue zero. Um conjunto \( D \subset [a,b] \) tem medida zero se, para todo \( \varepsilon > 0 \), você pode cobrir \( D \) com uma coleção enumerável de intervalos cujo comprimento total é menor que \( \varepsilon \). As descontinuidades podem ser escondidas dentro de intervalos que, tomados em conjunto, ocupam tão pouco da reta real quanto você quiser. Dois exemplos mostram o que isso significa na prática.

> A medida de Lebesgue é a maneira padrão de atribuir comprimento a subconjuntos da reta real. Para um intervalo \( [c,d] \), ela é igual a \( d - c \). Um conjunto tem medida zero se pode ser coberto por intervalos de comprimento total arbitrariamente pequeno, ele não ocupa espaço na reta em nenhum sentido significativo. Conjuntos finitos e enumeráveis, como os racionais, todos têm medida zero.


A função de Dirichlet é definida como:

\[
f(x) =
\begin{cases}
1 & x \in \mathbb{Q} \\[6pt]
0 & x \notin \mathbb{Q}
\end{cases}
\]

Ela é descontínua em todo ponto de \( [a,b] \), então seu conjunto de descontinuidades é o intervalo inteiro, que não tem medida zero. Ela não é integrável à Riemann. Todo subintervalo contém tanto racionais quanto irracionais, então todo \( M_i = 1 \) e todo \( m_i = 0 \), o que dá \( U(f,P) - L(f,P) = b - a \) para toda partição \( P \), independentemente de quão fina ela seja.


A função de Thomae é definida como

\[
t(x) =
\begin{cases}
0 & x \notin \mathbb{Q} \\
\dfrac{1}{q} & x = \dfrac{p}{q} \text{ na forma irredutível}
\end{cases}
\]

Ela é descontínua exatamente nos racionais e contínua em todo irracional. Os racionais em \( [a,b] \) formam um conjunto enumerável, e todo conjunto enumerável tem medida zero. Portanto, a função de Thomae é integrável à Riemann e sua integral em qualquer intervalo é zero, apesar de ser descontínua em infinitos pontos.

## Reconhecendo a integrabilidade de Riemann

Quando você encontra uma função limitada \( f \) em \( [a,b] \) e precisa decidir se ela é integrável à Riemann, a seguinte sequência de verificações geralmente resolve a questão rapidamente.

+ Se \( f \) é contínua em \( [a,b] \), então ela é integrável.
+ Se \( f \) é monótona em \( [a,b] \), então ela é integrável.
+ Se \( f \) tem apenas um número finito de descontinuidades, então ela é integrável.
+ Se as descontinuidades de \( f \) formam um conjunto de medida zero, então ela é integrável.
+ Se \( f \) é descontínua em um conjunto que não pode ser tornado pequeno, mostre que \( U(f,P) - L(f,P) \) permanece limitado longe de zero para toda partição \( P \). Então \( f \) não é integrável à Riemann.
