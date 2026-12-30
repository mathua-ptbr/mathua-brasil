> Conteúdo adaptado de [Algebrica](https://algebrica.org/convexity-and-concavity-of-functions/), CC BY-NC 4.0

## Introdução

O estudo do [comportamento de uma função](<../analyzing-the-graphs-of-functions/>) envolve não apenas determinar onde ela [cresce ou decresce](<../increasing-and-decreasing-functions/>), mas também compreender como seu gráfico se curva dentro de um intervalo. Uma [função](<../functions/>) pode ser inteiramente crescente ou decrescente em uma região e ainda assim exibir formas geométricas distintas: a curva pode arquear-se para cima ou para baixo, afetando a aparência geral do gráfico e a natureza de sua variação.

Essas características qualitativas são descritas pelas noções de **convexidade** e **concavidade**. Do ponto de vista geométrico, elas caracterizam se o gráfico está acima ou abaixo de suas retas tangentes; analiticamente, são determinadas pelo sinal da segunda [derivada](<../derivatives/>), que quantifica a curvatura da função. Estabelecer essa conexão fornece um critério preciso para identificar como uma função se curva ao longo de seu domínio.

## Convexidade

Dizemos que uma função \(f\) é convexa em um intervalo quando, para quaisquer dois pontos \(a\) e \(b\) dentro desse intervalo, a reta que conecta \((a, f(a))\) e \((b, f(b))\) permanece acima do gráfico de \(f\) em todos os pontos entre \(a\) e \(b\). Em outras palavras, a corda que liga esses dois pontos não fica abaixo da curva.

![](/diagrams/algebrica/convexity-1-1.png)

A equação da reta secante que passa pelos pontos \((a, f(a))\) e \((b, f(b))\) é

\[h(x) = \frac{f(b)-f(a)}{b-a}(x-a) + f(a) \]

Para que a função \(f\) seja convexa, essa reta deve estar acima do gráfico de \(f\) para todo \(x\) no intervalo entre \(a\) e \(b\). Essa exigência pode ser expressa pela desigualdade \(h(x) > f(x)\), que explicitamente se torna:

\[\frac{f(b)-f(a)}{b-a}(x-a) + f(a) > f(x) \]

Reorganizando os termos, obtemos:

\[\frac{f(b)-f(a)}{b-a}(x-a) > f(x) - f(a) \]

e, consequentemente:

\[\frac{f(b)-f(a)}{b-a} > \frac{f(x)-f(a)}{x-a} \]

##### A expressão destaca como a convexidade força o coeficiente angular da secante em todo o intervalo \([a,b]\) a dominar os coeficientes angulares em qualquer subintervalo mais curto que comece em \(a\) (por exemplo, a reta que conecta \((f, f(a)))\) e \((k, f(k))\).

## Concavidade

Dizemos que uma função \(f\) é côncava em um intervalo quando, para quaisquer dois pontos \(a\) e \(b\) nesse intervalo, o segmento de reta que une \((a, f(a))\) e \((b, f(b))\) fica abaixo do gráfico de \(f\) em todos os pontos entre \(a\) e \(b\). De forma equivalente, a corda que conecta os dois pontos nunca fica acima da curva.

![O gráfico ilustra como a concavidade da função garante que toda reta secante fique abaixo da curva.](/diagrams/algebrica/convexity-1-2.png)

De modo análogo ao caso convexo, a equação da reta secante que passa pelos pontos ((a, f(a))) e ((b, f(b))) é

\[h(x) = \frac{f(b)-f(a)}{b-a}(x-a) + f(a) \]

Para que a função \(f\) seja côncava, essa reta deve ficar _abaixo_ do gráfico de \(f\) para todo \(x\) no intervalo entre \(a\) e \(b\). Essa condição pode ser expressa pela desigualdade (h(x) < f(x)), que explicitamente se torna:

\[\frac{f(b)-f(a)}{b-a}(x-a) + f(a) < f(x) \]

Reorganizando os termos, obtemos:

\[\frac{f(b)-f(a)}{b-a}(x-a) < f(x) - f(a) \]

e, consequentemente:

\[\frac{f(b)-f(a)}{b-a} < \frac{f(x)-f(a)}{x-a} \]

##### A expressão ilustra como a concavidade força o coeficiente angular da secante em todo o intervalo \([a,b]\) a ser menor que os coeficientes angulares em qualquer subintervalo mais curto que comece em \(a\) (como a reta que conecta \((a, f(a))\) e \((k, f(k))\).

## Critérios da segunda derivada para convexidade e concavidade

Uma maneira direta de determinar a curvatura de uma função, em termos de concavidade e convexidade, é examinar sua segunda derivada. Se uma função \(f(x)\) é diferenciável, o comportamento de sua segunda derivada \(f''(x)\) identifica os intervalos em que a função é côncava ou convexa. Em outras palavras, temos:

  * \(f''(x) > 0\), a função \(f(x)\) é convexa.
  * \(f''(x) < 0\), a função \(f(x)\) é côncava.
  * Os pontos em que \(f''(x) = 0\) são candidatos a mudanças de curvatura, marcando onde a função pode alternar entre concavidade e convexidade.


Consideremos, por exemplo, uma [função polinomial](<../polynomial-function/>) simples:

\[f(x) = x^{3} - 3x^{2} + 2x\]

Examinamos a concavidade e a convexidade da função analisando o comportamento de sua segunda derivada. Como primeiro passo, calculamos a primeira derivada de \(f(x)\), que, sendo um polinômio, pode ser obtida imediatamente:

\[f'(x)=3x^2−6x+2\]

Resolvendo a [inequação quadrática](<../quadratic-inequalities/>) associada, identificamos os valores para os quais a primeira derivada é positiva ou negativa e, portanto, os intervalos em que \(f(x)\) é crescente ou decrescente. Para:

\[f'(x)=3x^2−6x+2 \gt 0\]

obtemos:

\[x < \frac{3 - \sqrt{3}}{3} \quad \lor \quad x > \frac{3 + \sqrt{3}}{3}\]

Representando as soluções na reta real, podemos visualizar os intervalos em que a função \(f(x)\) é crescente ou decrescente:

| | \[\frac{3 - \sqrt{3}}{3} \]| \[\frac{3 + \sqrt{3}}{3} \]  
---|---|---|---  
\(f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\(f(x) \)| \( \nearrow \)| \( \searrow \)| \( \nearrow \)  
  
Agora analisamos o comportamento de \(f(x)\) em relação à sua convexidade e concavidade. Para isso, calculamos a segunda derivada de \(f(x)\), que é dada por:

\[f''(x) = 6x - 6 = 0 \]

A equação é satisfeita em \(x = 1\). Para \(x < 1\), a segunda derivada é negativa, o que significa que a função é côncava nesse intervalo. Para \(x > 1\), a segunda derivada torna-se positiva, de modo que a função é convexa.

| | \[1 \]  
---|---|---  
\(f''(x) \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\(f(x) \)| \( \bigcap \)| \( \bigcup \)  
Concavidade| Para baixo| Para cima  
  
Em \(x = 1\), a segunda derivada se anula, o que mostra que a função tem um [ponto de inflexão](<../maximum-minimum-and-inflection-points/>) em \((1, 0)\). De fato, temos:

\[f(1)=13−3⋅12+2⋅1=0\]

##### Isso confirma a eficácia da segunda derivada em descrever mudanças de curvatura e detectar pontos de inflexão.
