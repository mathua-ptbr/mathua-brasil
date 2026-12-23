## Completar o quadrado

![Representação visual de completar o quadrado](svg/completing-square.svg)

## Introdução

Completar o quadrado é uma técnica usada para reescrever um polinômio do 2º grau em uma forma que revela suas propriedades estruturais. Considere um polinômio da forma:

\[
p(x) = ax^2 + bx + c, \quad a \neq 0
\]

O objetivo é determinar constantes reais \( h \) e \( k \), que dependem de \( a \), \( b \) e \( c \), de modo que \( p(x) \) assuma a forma canônica

\[
p(x) = a(x + h)^2 + k
\]

O par \( (-h,\\, k) \) especifica o vértice da parábola correspondente. O valor \( k \) representa o mínimo de \( p \) quando \( a > 0 \) e o máximo quando \( a < 0 \). Igualando \( p(x) \) a zero, obtém-se a equação \( a(x+h)^2 = -k \), da qual as raízes podem ser obtidas extraindo a raiz quadrada de ambos os lados.


Para obter expressões explícitas para \( h \) e \( k \), o processo começa colocando \( a \) em evidência nos termos quadrático e linear:

\[
p(x) = a\\left(x^2 + \\frac{b}{a}x\\right) + c
\]

O passo crucial é somar e subtrair \( \\left(\\dfrac{b}{2a}\\right)^{\\!2} \) dentro dos parênteses, uma quantidade escolhida de modo que os três termos que envolvem \( x \) formem um trinômio quadrado perfeito:

\[
p(x) = a\\left(x^2 + \\frac{b}{a}x + \\left(\\frac{b}{2a}\\right)^{\\!2} - \\left(\\frac{b}{2a}\\right)^{\\!2}\\right) + c
\]

Reconhecer o trinômio quadrado perfeito permite reescrevê-lo na forma compacta:

\[
p(x) = a\\left[\\left(x + \\frac{b}{2a}\\right)^{\\!2} - \\frac{b^2}{4a^2}\\right] + c
\]

Distribuindo \( a \) e combinando os termos constantes, obtém-se:

\[
p(x) = a\\left(x + \\frac{b}{2a}\\right)^{\\!2} - \\frac{b^2}{4a} + c
\]

que é a forma canônica com:

\[
h = \\frac{b}{2a} \qquad k = c - \\frac{b^2}{4a}
\]

## Interpretação geométrica

A identidade algébrica que fundamenta o método de completar o quadrado permite uma interpretação geométrica direta. Considere a seguinte expressão:

\[
x^2 + 6x + 9
\]

Cada termo representa a área de uma região geométrica específica: \( x^2 \) corresponde a um quadrado de lado \( x \); \( 6x \) representa a área combinada de dois retângulos, cada um medindo \( x \\times 3 \); e 9 denota a área de um quadrado de lado 3. Quando essas três regiões são dispostas em torno de um vértice comum, elas preenchem um quadrado maior de lado \( x + 3 \), confirmando assim a identidade:

\[
x^2 + 6x + 9 = (x + 3)^2
\]

Esse raciocínio geométrico se aplica precisamente quando o termo constante é igual ao quadrado da metade do coeficiente linear, como em um polinômio com raiz dupla. Igualando a expressão a zero, obtém-se a equação \( (x+3)^2 = 0 \), cuja única solução é \( x = -3 \). No caso geral, completar o quadrado fornece a correção necessária algebricamente, mesmo quando a configuração resultante não corresponde a uma realização geométrica concreta sobre os números reais positivos.

> Quando os coeficientes são inteiros pequenos e o polinômio se fatora facilmente, essa abordagem geométrica costuma ser mais direta do que usar a fórmula de Bhaskara. Sua eficácia diminui quando o coeficiente líder ou o termo linear contém frações ou números irracionais, pois a aritmética se torna mais complexa e a fórmula de Bhaskara é geralmente preferível.

## Exemplo 1

Uma aplicação do método pode ser demonstrada usando a seguinte equação do 2º grau:

\[
3x^2 - 4x - 1 = 0
\]

O termo constante é movido para o lado direito, e ambos os lados são divididos por 3:

\[
x^2 - \\frac{4}{3}x = \\frac{1}{3}
\]

O valor somado a ambos os lados é o quadrado da metade do coeficiente de \( x \), especificamente:

\[
\\left(\\frac{1}{2} \\cdot \\frac{4}{3}\\right)^{\\!2} = \\left(\\frac{2}{3}\\right)^{\\!2} = \\frac{4}{9}
\]

\[
x^2 - \\frac{4}{3}x + \\frac{4}{9} = \\frac{1}{3} + \\frac{4}{9}
\]

Nesse ponto, o lado esquerdo forma um trinômio quadrado perfeito:

\[
\\left(x - \\frac{2}{3}\\right)^{\\!2} = \\frac{3}{9} + \\frac{4}{9} = \\frac{7}{9}
\]

Extraindo a raiz quadrada de ambos os lados, obtém-se

\[
x - \\frac{2}{3} = \\pm\\,\\frac{\\sqrt{7}}{3}
\]

A equação tem duas raízes reais:

\[
x = \\frac{2 \\pm \\sqrt{7}}{3}
\]

> Quando os coeficientes não são inteiros pequenos, completar o quadrado costuma ser mais trabalhoso do que aplicar diretamente a fórmula de Bhaskara. O segundo método é geralmente preferível nesses casos.


## Dedução da fórmula de Bhaskara

Uma das principais aplicações de completar o quadrado é que ele produz a fórmula de Bhaskara como consequência direta, e não como um resultado independente. A dedução começa com a equação geral do 2º grau:

\[
ax^2 + bx + c = 0 \quad a \neq 0.
\]

Dividindo ambos os lados por \( a \) e transpondo o termo constante para o lado direito:

\[
x^2 + \\frac{b}{a}x = -\\frac{c}{a}
\]

Somando \( \\left(\\dfrac{b}{2a}\\right)^{\\!2} \) a ambos os lados, completa-se o quadrado à esquerda:

\[
x^2 + \\frac{b}{a}x + \\left(\\frac{b}{2a}\\right)^{\\!2} = \\left(\\frac{b}{2a}\\right)^{\\!2} - \\frac{c}{a}
\]

Isso resulta em:

\[
\\left(x + \\frac{b}{2a}\\right)^{\\!2} = \\frac{b^2 - 4ac}{4a^2}
\]

Extraindo a raiz quadrada de ambos os lados e resolvendo para \( x \), obtemos:

\[
x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}
\]

> Essa dedução mostra que a fórmula de Bhaskara é uma consequência direta de completar o quadrado aplicado à equação geral do 2º grau.


A expressão \( b^2 - 4ac \), que aparece sob a raiz quadrada na fórmula de Bhaskara, é chamada de discriminante da equação. Seu sinal determina a natureza das raízes:

+ Quando \( b^2 - 4ac > 0 \), a equação tem duas raízes reais distintas.
+ Quando \( b^2 - 4ac = 0 \), ela tem uma única raiz real dupla.
+ Quando \( b^2 - 4ac < 0 \), não há raízes reais, pois a raiz quadrada de um número negativo não está definida em \( \\mathbb{R} \).
