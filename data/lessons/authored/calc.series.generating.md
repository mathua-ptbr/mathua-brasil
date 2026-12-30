# Funções geradoras ordinárias como séries

## Da sequência à série

Uma função geradora empacota uma sequência em uma série de potências: \(G(x) = \sum a_n x^n\). Para \(a_n = n\) a série é \(x + 2x^2 + 3x^3 + \cdots\), que soma \(x/(1-x)^2\) dentro do intervalo unitário. Em \(x = 0,1\) os três primeiros termos dão 0,12 contra o valor fechado 0,1235.

## Extraindo um coeficiente

O coeficiente é recuperado por derivação: \(a_n = G^{(n)}(0)/n!\). Para \(G(x) = 1/(1-2x) = \sum 2^n x^n\) o coeficiente de \(x^3\) é 8. Três derivadas em zero dão \(48/6 = 8\). A divisão na forma fechada costuma ser o caminho mais curto quando o padrão é visível.

## A função geradora geométrica

A função geradora geométrica é o caso base: \(\sum x^n = 1/(1-x)\) tem todos os coeficientes iguais a 1. Em \(x = 1/2\) a série totaliza 2. Derivar e multiplicar por \(x\) dá \(x/(1-x)^2 = \sum n x^n\), que em \(x = 1/2\) também totaliza 2, logo \(\sum n/2^n = 2\).

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando há um segundo método disponível, compare os dois resultados antes de prosseguir.
