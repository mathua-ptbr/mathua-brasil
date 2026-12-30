## Enunciado

O teorema do valor médio para integrais é bastante simples e pode ser compreendido intuitivamente sem sequer examinar seu enunciado formal e sua demonstração. Considere o gráfico de uma função definida e contínua em um dado intervalo. O valor médio da função está entre seu mínimo e seu máximo e, pela continuidade, a função o atinge pelo menos uma vez. Se considerarmos a reta horizontal nesse valor como um limiar, a área entre o gráfico e a reta onde o gráfico está acima dela cancela a área correspondente onde o gráfico está abaixo dela. Quando a função é não negativa, sua integral no intervalo é, portanto, a área de um retângulo cuja base é o intervalo escolhido e cuja altura é o valor médio. Tenha em mente desde o início que a principal aplicação deste teorema está na demonstração do primeiro teorema fundamental do cálculo, onde ele converte o quociente de diferenças da função de acumulação em um valor do integrando.

Apresentamos agora o enunciado formal. Seja $f$ uma função contínua em um intervalo fechado e limitado $[a, b]$ com $a < b.$ Então existe um ponto $c \in [a, b]$ tal que:

$$\int_a^b f(x) \ dx = f(c)(b - a) \tag{1}$$

Na prática, a integral definida de $f$ no intervalo é igual à integral da função constante $f(c)$ no mesmo intervalo, cujo comprimento é representado na fórmula pela diferença $(b-a)$. Quando $f$ é não negativa, a identidade $(1)$ mostra que a região entre o gráfico e o eixo horizontal tem a mesma área que um retângulo de base $b - a$ e altura $f(c).$ A identidade também pode ser escrita como:

$$\int_a^b (f(x) - f(c)) \ dx = 0 \tag{2}$$

Essa segunda identidade descreve a relação entre as áreas sombreadas na figura a seguir. No intervalo $[a, b],$ a área entre o gráfico de $f$ e a reta $y = f(c)$ onde o gráfico está acima da reta é igual à área correspondente onde o gráfico está abaixo dela. Na figura, $M = f(x_M)$ é o valor máximo de $f$ no intervalo, e $m = f(x_m)$ é seu valor mínimo. Como veremos na próxima seção, esses valores são usados na demonstração do teorema.

![Um gráfico contínuo com áreas totais iguais acima e abaixo da reta horizontal em seu valor médio](/diagrams/algebrica/mean-value-theorem-for-integrals-1.svg)

> Tenha em mente que a continuidade é a única hipótese do teorema a respeito de $f.$ A diferenciabilidade não é exigida, e a conclusão permanece válida quando $f$ não é diferenciável em nenhum ponto de $(a, b).$

## Demonstração

A demonstração do teorema também é bastante simples. Sabemos que uma função contínua em um intervalo fechado e limitado é integrável à Riemann. Pelo teorema de Weierstrass, $f$ também atinge um mínimo e um máximo em $[a, b],$ nos pontos $x_m$ e $x_M,$ respectivamente:

$$m = f(x_m) \qquad M = f(x_M)$$

Todo valor de $f$ está entre esses dois números, logo $m \leq f(x) \leq M$ para todo $x \in [a, b].$ A propriedade de comparação para integrais definidas, aplicada às funções constantes $m$ e $M,$ fornece:

$$m(b - a) \leq \int_a^b f(x) \ dx \leq M(b - a)$$

Dividindo por $b - a$ obtemos:

$$m \leq \frac{1}{b - a} \int_a^b f(x) \ dx \leq M \tag{3} $$

Denote por $\mu$ o termo do meio. Então:

$$f(x_m) \le \mu \le f(x_M)$$

Pelo teorema do valor intermediário, existe um ponto $c$ no intervalo fechado com extremidades $x_m$ e $x_M$ tal que $f(c) = \mu.$ Como $x_m$ e $x_M$ pertencem ambos a $[a, b],$ o mesmo vale para $c.$ Multiplicando $f(c) = \mu$ por $b - a$ obtemos então a identidade $(1)$.

> Além da integrabilidade à Riemann, a demonstração usa duas consequências da continuidade. Os extremos $m$ e $M$ são valores da função, e a função atinge todos os valores entre eles.

- - -

O ponto $c$ também pode ser escolhido no intervalo aberto $(a, b).$ Suponha que $m < \mu < M.$ Então $f(x_m) \neq \mu$ e $f(x_M) \neq \mu,$ de modo que o ponto $c$ fornecido pelo teorema do valor intermediário está estritamente entre $x_m$ e $x_M.$ Ambos os pontos pertencem a $[a, b],$ logo $c \in (a, b).$

Suponha, em vez disso, que $\mu = M.$ A função $M - f$ é contínua e não negativa em $[a, b],$ e sua integral é zero porque:

$$\int_a^b (M - f(x)) \ dx = M(b - a) - \mu(b - a) = 0 \tag{4}$$

Se $M - f$ fosse positiva em algum ponto $x_0,$ a continuidade forneceria um subintervalo $J \subseteq [a, b]$ de comprimento positivo $\ell$ no qual:

$$M - f(x) \geq \frac{1}{2}(M - f(x_0))$$

Seguiria que:

$$\int_a^b (M - f(x)) \ dx \geq \int_J (M - f(x)) \ dx \geq \frac{M - f(x_0)}{2} \ell > 0$$

Isso contradiz o fato de que a integral em $(4)$ é zero. Assim, $f$ é constante e igual a $M,$ e todo ponto interior satisfaz $f(c) = \mu$ (o caso $\mu = m$ é simétrico).

## O valor médio de uma função

Para uma função $f$ integrável à Riemann em $[a, b],$ o termo do meio em $(3)$ é o valor médio de $f$ no intervalo, também chamado de média integral:

$$\mu = \frac{1}{b - a} \int_a^b f(x) \ dx$$

A definição estende o conceito de média aritmética da estatística para funções de uma variável contínua por meio de um limite de somas de Riemann. Suponha que dividamos o intervalo $[a, b]$ em $n$ subintervalos de comprimento igual $\Delta x = (b - a)/n,$ e amostremos $f$ no extremo direito $x_k = a + k \Delta x$ de cada subintervalo. Como $\Delta x/(b - a) = 1/n,$ a média aritmética dos $n$ valores amostrados pode ser reescrita como:

$$\frac{1}{n} \sum_{k=1}^{n} f(x_k) = \frac{1}{b - a} \sum_{k=1}^{n} f(x_k) \Delta x$$

A expressão à direita é uma soma de Riemann de $f$ em $[a, b],$ dividida pelo comprimento do intervalo; quando $n \to \infty,$ essa expressão converge para $\mu.$ O valor médio é, portanto, o limite das médias aritméticas de amostras tomadas de partições cada vez mais finas.

Como exemplo concreto, se $v(t)$ é a velocidade de um ponto que se move ao longo de uma reta e $t_1 < t_2$ são dois instantes distintos, a integral de $v$ em $[t_1, t_2]$ é o deslocamento nesse intervalo de tempo. A velocidade média no intervalo é:

$$\mu = \frac{1}{t_2 - t_1} \int_{t_1}^{t_2} v(t) \ dt$$

Esse valor é a velocidade constante que produziria o mesmo deslocamento no mesmo tempo. Quando a velocidade é contínua, existe um instante $c \in [t_1, t_2]$ no qual $v(c) = \mu.$

## Um esclarecimento terminológico

Para evitar confusão, lembre-se de que o teorema do valor médio para integrais é bastante diferente do outro teorema do valor médio, também conhecido como teorema de Lagrange. Se $f$ é contínua em $[a, b]$ e diferenciável em $(a, b),$ este último fornece um ponto $c \in (a, b)$ no qual a derivada é igual ao quociente de diferenças determinado pelas extremidades do intervalo:

$$f'(c) = \frac{f(b) - f(a)}{b - a} \tag{5}$$

Em contrapartida, como vimos logo acima, o teorema do valor médio para integrais afirma que um integrando é igual ao seu valor médio em algum ponto do intervalo em consideração:

$$f(c) = \frac{1}{b - a} \int_a^b f(x) \ dx$$

Embora os dois teoremas tenham hipóteses e conclusões diferentes, o teorema fundamental do cálculo estabelece uma conexão entre eles. Em particular, o segundo teorema fundamental do cálculo afirma que, se $f$ é contínua em $[a, b]$ e $F$ é qualquer primitiva de $f,$ então a integral definida em $[a, b]$ é:

$$\int_a^b f(x) \ dx = F(b) - F(a)$$

A identidade $(5)$ torna-se então:

$$F(b) - F(a) = F'(c)(b - a)$$

Este é o teorema de Lagrange aplicado a $F.$ Reciprocamente, o teorema de Lagrange aplicado a uma primitiva de uma função contínua $f$ fornece o teorema do valor médio para integrais. É importante lembrar que, para uma função $F$ com derivada contínua, os dois teoremas são equivalentes.

## O que acontece sem continuidade

Muitos teoremas sobre funções assumem continuidade, e suas conclusões dependem dessa hipótese. Para uma função limitada e integrável à Riemann, as mesmas desigualdades valem, mas com o ínfimo e o supremo no lugar do mínimo e do máximo. A relação $(3)$ pode, portanto, ser reescrita como:

$$\inf_{[a, b]} f \leq \frac{1}{b - a} \int_a^b f(x) \ dx \leq \sup_{[a, b]} f$$

Neste caso também, o valor médio permanece definido e está entre esses limites mas, ao contrário do que vimos até agora, a função não precisa atingi-lo. Considere a seguinte função degrau no intervalo $[0, 2]:$

$$
f(x) = \begin{cases} 0 & \text{se } 0 \leq x < 1 \\[6pt] 1 & \text{se } 1 \leq x \leq 2 \end{cases}
$$

A função $f$ é limitada e tem apenas uma descontinuidade, logo é integrável à Riemann, e sua integral em $[0, 2]$ é igual a 1 (um cálculo bastante simples basta para verificar isso). O valor médio é, portanto, $1/2,$ mas, como se pode ver, a função nunca assume esse valor porque sua imagem é $\{\ 0, 1 \ \}.$ Assim, limitação e integrabilidade à Riemann não bastam para a conclusão.


> A demonstração do teorema se aplica a toda função integrável à Riemann que atinge seus extremos e tem a propriedade do valor intermediário. O teorema de Darboux mostra que esta última propriedade pode valer sem continuidade, pois toda derivada tem a propriedade do valor intermediário, mesmo quando a derivada é descontínua.

## A forma ponderada

O teorema do valor médio para integrais também tem uma forma na qual os valores de $f$ são ponderados por um peso. Seja $f$ contínua em $[a, b]$ e seja $g$ integrável à Riemann e não negativa no mesmo intervalo. Sob essas condições, existe $c \in [a, b]$ tal que:

$$\int_a^b f(x) g(x) \ dx = f(c) \int_a^b g(x) \ dx \tag{6}$$

Se $g(x) = 1,$ obtemos a identidade $(1),$ e a demonstração segue os mesmos dois passos. Multiplicando as desigualdades $m \leq f(x) \leq M$ por $g(x)$ obtemos:

$$m g(x) \leq f(x) g(x) \leq M g(x)$$

O produto $fg$ é integrável à Riemann, e integrando os três termos obtemos:

$$m \int_a^b g(x) \ dx \leq \int_a^b f(x) g(x) \ dx \leq M \int_a^b g(x) \ dx \tag{7}$$

Defina $G = \int_a^b g(x) \ dx$ e considere os seguintes casos:

+ se $G = 0,$ segue de $(7)$ que a integral do produto $fg$ é zero, e portanto a identidade $(6)$ vale para toda escolha de $c;$
+ se $G > 0,$ dividindo $(7)$ por $G$ mostra que $\frac{1}{G} \int_a^b f(x) g(x) \ dx$ está entre $m$ e $M,$ e o teorema do valor intermediário fornece um ponto $c$ tal que:

$$f(c) = \frac{1}{G} \int_a^b f(x) g(x) \ dx$$

O teorema foi demonstrado para um peso não negativo, mas a mesma conclusão vale quando $g$ é não positiva em todo o intervalo. Neste caso, a função $-g$ é não negativa, logo satisfaz as hipóteses do caso já demonstrado.

- - -

A identidade $(6)$ é o enunciado do primeiro teorema do valor médio para integrais. Em uma segunda forma, $g$ é suposta monótona em vez de ter sinal constante, e $f$ precisa apenas ser integrável à Riemann. Sob essas hipóteses, existe $\xi \in [a, b]$ tal que:

$$\int_a^b f(x) g(x) \ dx = g(a) \int_a^{\xi} f(x) \ dx + g(b) \int_{\xi}^b f(x) \ dx$$

Essa forma é usada em demonstrações dos testes de Dirichlet e de Abel para a convergência de integrais impróprias com integrandos oscilatórios.

## Alguns exemplos

Considere um exemplo prático no qual calculamos o valor médio da função raiz quadrada e encontramos um ponto onde esse valor é atingido. Temos:

$$\int_0^9 \sqrt{x} \ dx = \left[ \frac{2}{3} x^{3/2} \right]_0^9 = \frac{2}{3} \cdot 27 = 18$$

O intervalo tem comprimento 9, logo o valor médio é:

$$\mu = \frac{1}{9} \int_0^9 \sqrt{x} \ dx = \frac{18}{9} = 2$$

Para localizar o ponto, resolvemos $f(c) = \mu,$ isto é, $\sqrt{c} = 2,$ obtendo $c = 4,$ que está no interior do intervalo $(0, 9).$

O ponto $c = 4$ está à esquerda de 4,5, o ponto médio do intervalo. Como $\sqrt{x} > 2$ para $x \in (4, 9],$ a função está acima de seu valor médio em um intervalo de comprimento 5, que é mais da metade do comprimento de $[0, 9].$

- - -

Como vimos na discussão teórica, o teorema garante a existência do ponto $c$ mas não sua unicidade. Considere, por exemplo, a seguinte integral:

$$\int_0^{\pi} \sin x \ dx = \left[ -\cos x \right]_0^{\pi} = -\cos \pi + \cos 0 = 1 + 1 = 2$$

O intervalo tem comprimento $\pi,$ logo o valor médio é:

$$\mu = \frac{2}{\pi} \approx 0,6366$$

Os pontos admissíveis são as soluções de $\sin c = 2/\pi$ em $[0, \pi].$ Neste intervalo, como a função seno é periódica, ela assume cada valor em $(0, 1)$ exatamente duas vezes, em dois pontos simétricos em relação a $\pi/2,$ de modo que as duas soluções podem ser escritas em termos da função arco-seno:

$$c_1 = \arcsin \frac{2}{\pi} \approx 0,690$$

$$c_2 = \pi - \arcsin \frac{2}{\pi} \approx 2,451$$


É importante, portanto, lembrar que o conjunto de pontos admissíveis $c$ pode consistir em um único ponto, um conjunto finito, ou um intervalo inteiro quando $f$ é constante.

- - -

Por fim, considere um último exemplo no qual a forma ponderada altera tanto a média quanto o ponto onde ela é atingida. Tome a função potência $f(x) = x^2$ com o peso $g(x) = x$ em $[0, 2].$ A função $f$ é contínua e $g$ é não negativa no intervalo, logo as hipóteses do teorema são satisfeitas. As duas integrais são:

$$\int_0^2 x^2 \cdot x \ dx = \left[ \frac{x^4}{4} \right]_0^2 = 4$$

$$\int_0^2 x \ dx = \left[ \frac{x^2}{2} \right]_0^2 = 2$$

A média ponderada de $f$ é o quociente da primeira integral pela segunda, ou seja, $4/2 = 2.$ Fazendo $f(c) = 2$ obtemos $c^2 = 2,$ cujas soluções são $\pm \sqrt{2}.$ Apenas a solução positiva pertence ao intervalo, logo:

$$c = \sqrt{2} \approx 1,414$$

Para comparação, a média não ponderada da mesma função no mesmo intervalo é:

$$\frac{1}{2} \int_0^2 x^2 \ dx = \frac{1}{2} \cdot \frac{8}{3} = \frac{4}{3}$$

Esse valor é atingido onde $c^2 = 4/3,$ isto é, em $c = 2/\sqrt{3} \approx 1,155.$ Com o peso $x,$ a parte direita do intervalo é ponderada mais fortemente que a parte esquerda, e $f$ é maior ali, de modo que a média ponderada excede a média não ponderada e o ponto onde ela é atingida se desloca para a direita.
