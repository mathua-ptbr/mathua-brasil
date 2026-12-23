> Conteúdo adaptado de [Algebrica](https://algebrica.org/uniform-distribution/), CC BY-NC 4.0

## Definição da distribuição uniforme

A distribuição uniforme é uma das distribuições contínuas mais simples de descrever. Ela modela uma variável aleatória que pode assumir qualquer valor dentro de um [intervalo](<../intervals/>) especificado, atribuindo a mesma probabilidade a todos os subintervalos de igual comprimento. Em outras palavras, os resultados possíveis estão distribuídos de maneira uniforme ao longo do intervalo, sem que nenhuma região seja mais provável que outra.

Em termos formais, dizemos que uma [variável aleatória contínua](<../continuous-random-variables/>) \( X \) segue uma distribuição uniforme no intervalo \(A = [a, b]\) se sua função densidade de probabilidade for constante nesse intervalo. Formalmente, temos:

\[U(x;a,b) = \begin{cases} \dfrac{1}{\,b - a\,} & x \in A \\\\[0.6em] 0 & x \notin A \end{cases} \]

Para quaisquer dois subintervalos \( I_1 \) e \( I_2 \) contidos em \([a, b]\) e que tenham o mesmo comprimento, a distribuição uniforme atribui a eles a mesma probabilidade. Se \( w \) denota a largura comum desses intervalos, então:

\[P(I_1) = P(I_2) = \frac{w}{\,b - a\,} \]

A imagem mostra a densidade da distribuição uniforme no intervalo \([a, b]\). A linha horizontal plana indica que cada valor entre \(a\) e \(b\) recebe a mesma probabilidade. Os extremos são representados por círculos abertos para destacar uma propriedade fundamental das distribuições contínuas: pontos individuais têm probabilidade zero, e temos:

\[P(X = x_0) = 0 \]

![A figura ilustra a densidade da distribuição uniforme no intervalo \[a,b\], mostrando sua altura constante e a igual probabilidade atribuída a todos os valores dentro do intervalo.](/diagrams/algebrica/uniform-distribution.png)

## Características principais

  * \[\text{1. } \quad U(x;a,b) = \frac{1}{b - a} \quad a \le x \le b \]

  * \[\text{2. } \quad \mu = E(X) = \frac{a + b}{2} \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \frac{(b - a)^{2}}{12} \]

  * \[\text{4. } \quad \sigma = \frac{b - a}{2\sqrt{3}} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição uniforme, mostrando como a probabilidade se distribui de maneira uniforme ao longo do intervalo e como sua média e sua variabilidade dependem apenas dos extremos \(a\) e \(b\).

## Média da distribuição uniforme

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição uniforme descreve o resultado médio que esperaríamos de uma variável aleatória que pode assumir qualquer valor entre \(a\) e \(b\) com igual probabilidade. Como a distribuição é completamente plana nesse intervalo, o cálculo do valor esperado é direto e decorre da definição geral:

\[\mu = E(X) = \int_{a}^{b} x\, U(x;a,b) \, dx \]

Para a distribuição uniforme, a função densidade de probabilidade é constante:

\[f(x) = \frac{1}{b - a} \qquad \text{for } a \le x \le b \]

Substituindo essa expressão na [integral](<../definite-integrals/>), obtemos:

\[E(X) = \int_{a}^{b} x \frac{1}{b - a} \, dx \]

Como a densidade não varia ao longo do intervalo, podemos simplesmente colocá-la em evidência fora da integral:

\[E(X) = \frac{1}{b - a} \int_{a}^{b} x \, dx \]

A integral restante é elementar. A primitiva de \(x\) é \(x^{2}/2\), então, calculando-a entre \(a\) e \(b\), obtemos:

\[\int_{a}^{b} x \, dx = \frac{b^{2}}{2} - \frac{a^{2}}{2} \]

Substituindo isso de volta na expressão do valor esperado, obtemos:

\[E(X) = \frac{1}{b - a} \left( \frac{b^{2} - a^{2}}{2} \right) \]

Observando que \( b^{2} - a^{2} = (b - a)(b + a) \), a expressão se simplifica de forma elegante para:

\[E(X) = \frac{b + a}{2} \]

##### Isso mostra que a média da distribuição uniforme é exatamente o ponto médio do intervalo \([a, b]\).

## Variância da distribuição uniforme

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição uniforme descreve o quanto se espera que a variável aleatória se disperse em torno de sua média. Enquanto a média identifica o valor central do intervalo, a variância quantifica o quão concentrados ou dispersos estão os resultados ao longo de \([a, b]\). Como a distribuição uniforme atribui a mesma densidade a cada ponto do intervalo, sua variabilidade depende inteiramente do comprimento desse intervalo. Formalmente, a variância de uma variável aleatória contínua é definida como:

\[\sigma^{2} = \mathrm{Var}(X) = E(X^{2}) - [E(X)]^{2} \]

Partindo da função densidade de probabilidade da distribuição uniforme, temos:

\[E(X^{2}) = \int_{a}^{b} x^{2} U(x;a,b)\, dx \]

Para a distribuição uniforme, a densidade é:

\[U(x;a,b) = \frac{1}{b - a} \]

Substituindo essa expressão na fórmula, obtemos:

\[E(X^{2}) = \int_{a}^{b} x^{2} \frac{1}{b - a} \, dx = \frac{1}{b - a} \int_{a}^{b} x^{2}\, dx \]

A integral de \(x^{2}\) é simples de calcular:

\[\int_{a}^{b} x^{2}\, dx = \frac{b^{3}}{3} - \frac{a^{3}}{3} \]

Assim, temos:

\[E(X^{2}) = \frac{1}{b - a} \left( \frac{b^{3} - a^{3}}{3} \right) \]

Usando a [fatoração](<../notable-products/>) \( b^{3} - a^{3} = (b - a)(b^{2} + ab + a^{2}) \), a expressão se simplifica para:

\[E(X^{2}) = \frac{b^{2} + ab + a^{2}}{3} \]

Combinamos agora isso com a média da distribuição uniforme,

\[E(X) = \frac{a + b}{2} \]

de modo que:

\[[E(X)]^{2} = \left( \frac{a + b}{2} \right)^{2} = \frac{a^{2} + 2ab + b^{2}}{4} \]

Reunindo tudo, obtemos:

\[\mathrm{Var}(X) = \frac{b^{2} + ab + a^{2}}{3} \- \frac{a^{2} + 2ab + b^{2}}{4} \]

Após simplificar a expressão, a variância se reduz à forma:

\[\sigma^{2} = \mathrm{Var}(X) = \frac{(b - a)^{2}}{12} \]

## Relação entre a distribuição uniforme e a distribuição beta

Há uma conexão entre a distribuição uniforme e a [distribuição beta](<../beta-distribution>) \(B(x),\alpha,\beta\). Quando os dois parâmetros de forma são ambos iguais a um, isto é, \( \alpha = 1 \) e \( \beta = 1 \), a densidade da distribuição beta se torna perfeitamente plana no intervalo \((0,1)\). A função densidade de probabilidade de uma distribuição beta é:

\[B(x;\alpha,\beta) = \frac{x^{\alpha - 1} (1 - x)^{\beta - 1}}{B(\alpha,\beta)} \] \[0 < x < 1 \]

Fazendo \( \alpha = 1 \) e \( \beta = 1 \), ambos os expoentes no numerador se tornam zero, e a função beta resulta em \( B(1,1) = 1 \). Como resultado, a densidade se simplifica para:

\[B(x;1,1) = 1 \]

que é exatamente a densidade de uma variável aleatória uniforme em \((0,1)\).

## Exemplo 1

Uma máquina de corte industrial completa um ciclo em um tempo que varia ligeiramente devido a tolerâncias mecânicas e flutuações de temperatura. As medições mostram que o tempo de ciclo tem a mesma probabilidade de assumir qualquer valor entre 4,8 e 5,4 segundos. Seja \(X\) o tempo de ciclo em segundos, e suponha

\[X \sim \mathrm{U}(x; 4{,}8, 5{,}4) \]


Calcule a probabilidade de que um ciclo escolhido aleatoriamente dure menos de 5 segundos. A densidade de uma distribuição uniforme em \((a, b)\) é constante e igual a \(1/(b - a)\). Portanto,

\[P(X < 5) = \frac{5 - 4{,}8}{5{,}4 - 4{,}8} \]

Obtemos:

\[P(X < 5) = \frac{0{,}2}{0{,}6} = \frac{1}{3} \]

Assim, a probabilidade é aproximadamente 0,333.


Determine a probabilidade de que o tempo de ciclo esteja entre 5,1 e 5,3 segundos. Temos:

\[P(5{,}1 \le X \le 5{,}3) = \frac{5{,}3 - 5{,}1}{5{,}4 - 4{,}8} \]

Isso dá:

\[P(5{,}1 \le X \le 5{,}3) = \frac{0{,}2}{0{,}6} = \frac{1}{3} \]

Portanto, a probabilidade é novamente aproximadamente 0,333.


Encontre o tempo de ciclo esperado \(E(X)\). Para uma distribuição uniforme em \((a, b)\), temos:

\[E(X) = \frac{a + b}{2} \]

Assim:

\[E(X) = \frac{4{,}8 + 5{,}4}{2} = \frac{10{,}2}{2} = 5{,}1 \]

O tempo de ciclo esperado é 5,1 segundos.


Calcule a variância \(\mathrm{Var}(X)\). A variância de uma distribuição uniforme em \((a, b)\) é:

\[\mathrm{Var}(X) = \frac{(b - a)^{2}}{12} \]

Substituindo os valores, obtemos:

\[\mathrm{Var}(X) = \frac{(5{,}4 - 4{,}8)^{2}}{12} = \frac{0{,}6^{2}}{12} = \frac{0{,}36}{12} = 0{,}03 \]

Portanto, a variância é 0,03.
