# Integrais indefinidas


## Primitivas

A diferenciação associa a cada função uma única derivada por definição. O processo inverso pergunta se, para uma dada função \(f(x)\), existe uma função \(F(x)\) cuja derivada é exatamente \(f(x)\). Tal função é chamada de primitiva de \(f\). Formalmente, \(F(x)\) é uma primitiva de \(f(x)\) no intervalo \([a, b]\) se \(F\) é diferenciável em todo o \([a, b]\) e:

\[F'(x) = f(x), \quad \forall x \in [a, b]\]

Nem toda função admite uma primitiva em um dado intervalo. Uma condição suficiente é a continuidade: toda função contínua em um intervalo fechado \([a, b]\) admite uma primitiva nesse intervalo. A recíproca não vale em geral. Como exemplo, se \(f(x) = 3x^2\), uma primitiva é \(F(x) = x^3\), pois:

\[\frac{d}{dx} x^3 = 3x^2\]

Diferentemente das derivadas, as primitivas não são únicas. Como a derivada de qualquer constante é zero, as funções \(x^3\), \(x^3 + 5\) e \(x^3 - \frac{1}{2}\) são todas primitivas de \(3x^2\). De modo mais geral, se \(F(x)\) é uma primitiva de \(f(x)\), então \(F(x) + c\) também é, para qualquer \(c \in \mathbb{R}\), pois:

\[\frac{d}{dx}[F(x) + c] = F'(x) = f(x)\]

Reciprocamente, duas primitivas quaisquer da mesma função diferem por uma constante. Se \(F_1(x)\) e \(F_2(x)\) são ambas primitivas de \(f(x)\), então:

\[\frac{d}{dx}[F_1(x) - F_2(x)] = F\_1'(x) - F\_2'(x) = f(x) - f(x) = 0\]

o que implica \(F_1(x) - F_2(x) = c\) para alguma constante \(c \in \mathbb{R}\).


![O gráfico da função y = x² é uma parábola que passa pela origem. Sua derivada em um dado ponto representa a inclinação da reta tangente à curva nesse ponto.](/diagrams/algebrica/indefinite-integrals-1.svg)

![As funções y = x², y = x² + 2, y = x² + 4 e, de modo mais geral, todas as funções da forma y = x² + c diferem apenas por uma translação vertical. Como essa translação não altera a inclinação da curva, todas têm a mesma derivada: y′ = 2x.](/diagrams/algebrica/indefinite-integrals-2.svg)

## O que é a integral indefinida

A integral indefinida de uma função \(f(x)\) é o conjunto de todas as suas primitivas. Como duas primitivas quaisquer diferem por uma constante, toda a família é expressa como \(F(x) + c\) para \(c \in \mathbb{R}\), e é denotada por:

\[\int f(x) \\, dx = F(x) + c, \quad c \in \mathbb{R}\]

Dessa definição segue diretamente que:

\[\frac{d}{dx}\left[ \int f(x) \\, dx \right] = f(x)\]

Derivar uma integral indefinida retorna a função original. Essa relação é precisada pelo Teorema Fundamental do Cálculo, que estabelece a conexão formal entre diferenciação e integração.

## Exemplo 1

Encontre a primitiva de \(f(x) = 3x\) que passa pelo ponto \((2, 1)\). A primitiva geral é obtida integrando:

\[F(x) = \int 3x \\, dx = \frac{3}{2}x^2 + c\]

Para determinar a constante, impõe-se a condição \(F(2) = 1\):

\[\begin{align}
\frac{3}{2}(2)^2 + c &= 1 \\\\[6pt]
6 + c &= 1 \\\\[6pt]
c &= -5
\end{align}\]

A única primitiva que satisfaz a condição dada é \(F(x) = \frac{3}{2}x^2 - 5\).

## Propriedades de linearidade

A integral indefinida é um operador linear. A integral de uma soma de funções integráveis é igual à soma de suas integrais:

\[\int \left[ f(x) + g(x) \right] \\, dx = \int f(x) \\, dx + \int g(x) \\, dx \tag{1}\]

Um fator constante pode ser movido para fora do sinal de integral:

\[\int k f(x) \\, dx = k \int f(x) \\, dx, \quad \forall k \in \mathbb{R} \tag{2}\]

## Exemplo 2

Calcule a integral de \(f(x) = 3x^2 + 2x\). Aplicando a propriedade 1, a integral se divide em dois termos, cada um dos quais se enquadra na regra da potência:

\[\int (3x^2 + 2x) \\, dx = \int 3x^2 \\, dx + \int 2x \\, dx\]

As duas constantes de integração que surgem de cada termo se combinam em uma única constante arbitrária, resultando em \(x^3 + x^2 + c\) com \(c \in \mathbb{R}\).

## Exemplo 3

Calcule a integral de \(f(x) = 5\sin(x)\). Aplicando a propriedade 2, o fator constante é movido para fora da integral:

\[\int 5\sin(x) \\, dx = 5 \int \sin(x) \\, dx\]

Como a integral de \(\sin(x)\) é \(-\cos(x)\), o resultado é \(-5\cos(x) + c\) com \(c \in \mathbb{R}\).

## Integral de uma função potência

A integral de uma função potência \(x^a\) com \(a \in \mathbb{R}\) e \(a \neq -1\) é dada por:

\[\int x^a \\, dx = \frac{x^{a+1}}{a+1} + c\]

O caso \(a = -1\) exige um tratamento separado e é discutido na próxima seção.

## Exemplo 4

Calcule a seguinte integral:

\[\int (3x^4 + 5x^2) \\, dx\]

Aplicando a linearidade, os fatores constantes são movidos para fora e a regra da potência é aplicada a cada termo:

\[\int (3x^4 + 5x^2) \\, dx = 3 \int x^4 \\, dx + 5 \int x^2 \\, dx = 3 \cdot \frac{x^5}{5} + 5 \cdot \frac{x^3}{3} + c\]

O resultado é \(\dfrac{3}{5}x^5 + \dfrac{5}{3}x^3 + c\) com \(c \in \mathbb{R}\).

## Exemplo 5

Calcule a seguinte integral:

\[\int \left( 4x^3 - \frac{3}{\sqrt{x}} + 2\cos x \right) \\, dx\]

Aplicando a linearidade, a integral se divide em três termos:

\[\int 4x^3 \\, dx - \int 3x^{-1/2} \\, dx + \int 2\cos x \\, dx\]

O primeiro termo segue diretamente da regra da potência: \(\int 4x^3 \\, dx = x^4\). Para o segundo, reescrevendo \(\frac{1}{\sqrt{x}}\) como \(x^{-1/2}\) e aplicando a regra da potência com \(a = -\frac{1}{2}\), obtém-se \(\int 3x^{-1/2} \\, dx = 6\sqrt{x}\). O terceiro termo segue da integral padrão do cosseno: \(\int 2\cos x \\, dx = 2\sin x\).

Reunindo as três contribuições:

\[\int \left( 4x^3 - \frac{3}{\sqrt{x}} + 2\cos x \right) \\, dx = x^4 - 6\sqrt{x} + 2\sin x + c\]

> O resultado pode ser verificado derivando \(x^4 - 6\sqrt{x} + 2\sin x + c\) termo a termo, o que retorna o integrando original.

## A integral logarítmica

Quando \(a = -1\), a fórmula da regra da potência produz um denominador nulo e não se aplica. A integral nesse caso é:

\[\int \frac{1}{x} \\, dx = \ln |x| + c\]

Isso decorre do fato de que \(\frac{d}{dx} \ln |x| = \frac{1}{x}\), o que vale para todo \(x \neq 0\). O valor absoluto é necessário porque \(\ln\) está definido apenas para argumentos positivos, enquanto \(\frac{1}{x}\) está definido tanto em \((-\infty, 0)\) quanto em \((0, +\infty)\).

> A identidade \(\int \frac{1}{x} \\, dx = \ln |x| + c\) vale separadamente em \((-\infty, 0)\) e em \((0, +\infty)\). Em cada intervalo a constante arbitrária pode assumir um valor diferente, de modo que a primitiva mais geral de \(\frac{1}{x}\) em todo o seu domínio não é uma única expressão \(\ln |x| + c\) com uma constante, mas uma família definida por partes com constantes independentes nas duas componentes.

## Regras fundamentais de integração

|                  |                                                                                  |
| ---------------- | -------------------------------------------------------------------------------- |
| Linearidade        | \[ \int \left( f(x) + g(x)\right)\\, dx = \int f(x)\\, dx + \int g(x)\\, dx \] |
| Linearidade        | \[ \int k\\, f(x)\\, dx = k \int f(x)\\, dx \]                                 |
| Regra da potência       | \[ \int x^a\\, dx = \dfrac{x^{a+1}}{a+1} + c \quad a \neq -1 \]                |
| Caso logarítmico | \[ \int \dfrac{1}{x} \\,dx = \ln\|x\| + c \]                                   |
## Integrais comuns

A seguir está um resumo das integrais básicas mais comuns, úteis no cálculo e para transformar expressões complexas em formas mais simples e conhecidas.

+ \[\int \frac{1}{x} \\, dx = \ln |x| + c\] Leitura complementar

+ \[\int a^x \\, dx = \frac{1}{\ln a} \cdot a^x + c\] Leitura complementar

+ \[\int \sin x \\, dx = -\cos x + c\] Leitura complementar
+ \[\int \cos x \\, dx = \sin x + c\] Leitura complementar
+ \[\int \frac{1}{\sin^2x}\\, dx  = \cot x +c\] Leitura complementar
+ \[\int \frac{1}{\cos^2x}\\, dx  = \tan x +c\] Leitura complementar
+ \[\int \sec^2 x \\, dx = \tan x + c\] Leitura complementar
+ \[\int \sec x \tan x \\, dx = \sec x + c\] Leitura complementar
+ \[\int \csc^2 x \\, dx = -\cot x + c\] Leitura complementar
+ \[\int \csc x \cot x \\, dx = -\csc x + c\] Leitura complementar
+ \[\int \frac{dx}{1 + x^2} = \arctan x + c\]
+ \[\int \frac{dx}{\sqrt{1 - x^2}} = \arcsin x + c\]

> Essas identidades valem em qualquer intervalo em que o integrando esteja definido e seja contínuo.
