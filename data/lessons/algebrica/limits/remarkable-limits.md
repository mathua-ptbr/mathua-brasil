# Limites Fundamentais


## Introdução

Os limites notáveis desempenham um papel central na análise matemática. Eles são usados em cálculos e ajudam a descrever tanto o comportamento local das funções quanto o seu comportamento no infinito. Os casos mais importantes estão reunidos abaixo. Eles incluem expressões trigonométricas, exponenciais e logarítmicas, bem como comparações padrão entre grandezas que crescem sem limite e aquelas que tendem a zero.

## O limite fundamental trigonométrico

O limite trigonométrico mais fundamental e estruturalmente significativo é dado por:

\[
\lim_{x \to 0} \frac{\sin x}{x} = 1
\]

Esse resultado caracteriza a linearidade local da função seno na origem e é equivalente à seguinte afirmação:

\[
\left.\frac{d}{dx}\sin x\right|_{x=0} = 1
\]

A partir desse limite, segue diretamente que, para qualquer constante real a, temos:

\[\lim_{x \to 0} \frac{\sin(ax)}{ax} = 1\]
\[\lim_{x \to 0} \frac{\sin(ax)}{x} = a\]

## O limite da tangente

Para calcular o limite da tangente, considere a seguinte identidade:

\[
\frac{\tan x}{x} = \frac{\sin x}{x} \cdot \frac{1}{\cos x}
\]

Aplicando a continuidade da função cosseno na origem, obtemos:

\[
\lim_{x \to 0} \frac{\tan x}{x} = 1
\]

De modo mais geral, para qualquer constante real \(a\), temos:

\[
\lim_{x \to 0} \frac{\tan(ax)}{x} = a
\]

## O limite do cosseno

Um comportamento quadrático, ou de segunda ordem, surge no cálculo deste limite:

\[
\lim_{x \to 0} \frac{1 - \cos x}{x^2} = \frac{1}{2}
\]

Nesse caso, o numerador se anula quadraticamente em relação a \(x\), e não linearmente. A função cosseno é tangente à reta horizontal \(y = 1\) na origem: sua primeira derivada em \(x = 0\) é zero, e o primeiro termo não nulo em sua expansão de Taylor é de ordem \(x^2\). De fato:
\[
\cos x = 1 - \frac{x^2}{2} + o(x^2)
\]

> Aqui \( o(x^2) \) denota a notação o-pequeno, significando um termo que se torna desprezível em comparação com \( x^2 \) quando \( x \to 0 \).

Dividindo por \(x^2\), isola-se o termo quadrático dominante e obtém-se o limite. De modo mais geral, temos:

\[
\lim_{x \to 0} \frac{1 - \cos(ax)}{x^2} = \frac{a^2}{2}
\]

## O limite fundamental exponencial

A função exponencial apresenta comportamento de primeira ordem próximo à origem: o desvio em relação à constante 1 é linear em \(x\):
\[
\lim_{x \to 0} \frac{e^x - 1}{x} = 1
\]
Esse limite reflete o fato de que a derivada de \(e^x\) na origem é igual a um:
\[
\left.\frac{d}{dx}e^x\right|_{x=0} = 1
\]
Esse resultado segue diretamente da expansão de Taylor de \(e^x\) próximo à origem:
\[
e^x = 1 + x + \frac{x^2}{2!} + o(x^2)
\]
a partir da qual, dividindo por \(x\) e tomando o limite, obtém-se imediatamente 1, pois todos os termos de ordem superior se anulam. De modo mais geral, para qualquer constante real \(a\), temos:
\[
\lim_{x \to 0} \frac{e^{ax} - 1}{x} = a
\]
o que segue substituindo \(u = ax\) e reduzindo à forma padrão.

> Aqui \(n!\) denota o fatorial de \(n\), definido como o produto de todos os inteiros positivos até \(n\); em particular, \(2! = 2\).

## O limite fundamental logarítmico

Para o logaritmo natural, vale o seguinte limite:
\[
\lim_{x \to 0} \frac{\ln(1+x)}{x} = 1
\]
Esse resultado corresponde à derivada de \(\ln x\) calculada em \(x = 1\):
\[
\left.\frac{d}{dx}\ln x\right|_{x=1} = 1
\]
De modo mais geral, para qualquer constante real \(a\), temos:
\[
\lim_{x \to 0} \frac{\ln(1+ax)}{x} = a
\]

## Limites que definem funções exponenciais

Um limite padrão que define o número de Euler é dado por:
\[
\lim_{x \to 0} (1 + x)^{\frac{1}{x}} = e
\]
ou, equivalentemente, em sua forma discreta:
\[
\lim_{n \to \infty} \left(1 + \frac{1}{n}\right)^n = e
\]

> A forma discreta é obtida restringindo \(x\) a valores da forma \(\frac{1}{n}\), em que \(n\) é um inteiro positivo, de modo que \(x \to 0\) corresponde a \(n \to \infty\). A substituição fornece a sequência \(\left(1 + \frac{1}{n}\right)^n\), cujo limite quando \(n \to \infty\) coincide com o da forma contínua.

De modo mais geral, para qualquer constante real \(a\), temos:
\[
\lim_{x \to 0} (1 + ax)^{\frac{1}{x}} = e^{a}
\]

## Limites envolvendo funções potência

Para qualquer expoente real \(\alpha\), temos:
\[
\lim_{x \to 0} \frac{(1+x)^\alpha - 1}{x} = \alpha
\]

Esse resultado pode ser obtido usando a expansão binomial quando \(\alpha\) é racional, ou aplicando derivação logarítmica no caso geral.

## Equivalência assintótica

Os seguintes limites notáveis ilustram relações assintóticas locais:
\[
\sin x \sim x \qquad \tan x \sim x \qquad 1 - \cos x \sim \frac{x^2}{2}
\]
\[
e^x - 1 \sim x \qquad \ln(1+x) \sim x
\]
Mais precisamente, a notação \(f(x) \sim g(x)\) quando \(x \to 0\) indica que as duas funções são assintoticamente equivalentes próximo à origem, ou seja, que:
\[
\lim_{x \to 0} \frac{f(x)}{g(x)} = 1
\]
Cada uma dessas relações corresponde ao primeiro termo não nulo na expansão de Taylor local de uma função suave próximo a um ponto regular. Consequentemente, essas equivalências podem ser usadas para substituir expressões mais complexas por outras mais simples ao calcular limites.

## Interpretação estrutural

De uma perspectiva mais avançada, os limites notáveis servem como expressões da diferenciabilidade e da linearização local. Todo limite da forma:

\[ \lim_{x \to 0} \frac{f(x) - f(0)}{x} \]

corresponde à definição da derivada de \(f\) na origem. Os limites notáveis clássicos representam casos particulares em que essa derivada pode ser calculada explicitamente e então utilizada como método fundamental para tratar formas indeterminadas mais complexas.

## Resumo dos principais limites notáveis

|  |  |
|------------------|-------------------|
| \[\lim_{x \to 0} \frac{\sin x}{x}\] | \[1\] |
| \[\lim_{x \to 0} \frac{\sin(ax)}{ax}\] | \[1\] |
| \[\lim_{x \to 0} \frac{\sin(ax)}{x}\] | \[a\] |
| \[\lim_{x \to 0} \frac{\tan x}{x}\] | \[1\] |
| \[\lim_{x \to 0} \frac{\tan(ax)}{x}\] | \[a\] |
| \[\lim_{x \to 0} \frac{1-\cos x}{x^2}\] | \[\frac{1}{2}\] |
| \[\lim_{x \to 0} \frac{1-\cos(ax)}{x^2}\] | \[\frac{a^2}{2}\] |
| \[\lim_{x \to 0} \frac{e^x - 1}{x}\] | \[1\] |
| \[\lim_{x \to 0} \frac{e^{ax} - 1}{x}\] | \[a\] |
| \[\lim_{x \to 0} \frac{\ln(1+x)}{x}\] | \[1\] |
| \[\lim_{x \to 0} \frac{\ln(1+ax)}{x}\] | \[a\] |
| \[\lim_{x \to 0}(1 + x)^{1/x}\] | \[e\] |
| \[\lim_{n\to\infty}\left(1+\frac{1}{n}\right)^n\] | \[e\] |
| \[\lim_{x\to 0}(1+ax)^{1/x}\] | \[e^a\] |
| \[\lim_{x \to 0} \frac{(1+x)^\alpha - 1}{x}\] | \[\alpha\] |
