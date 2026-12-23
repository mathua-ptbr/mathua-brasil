> Conteúdo adaptado de [Algebrica](https://algebrica.org/mean-or-expected-value-of-a-random-variable/), CC BY-NC 4.0

## O que é o valor esperado de uma variável aleatória?

A [média](<../introduction-to-the-mean>) representa uma medida estatística fundamental que caracteriza a tendência central de um conjunto de dados. Ela reduz uma distribuição inteira a uma única quantidade informativa, indicando o ponto em torno do qual os valores se equilibram.

Entre os principais tipos de médias estão a [média aritmética](<../arithmetic-mean>) e a [média geométrica](<../geometric-mean>), ambas usadas para resumir um conjunto finito de valores numéricos. Enquanto essas medidas descrevem a tendência central de dados observados, o conceito de média também pode ser estendido às [variáveis aleatórias discretas](<../discrete-random-variables>) e às [variáveis aleatórias contínuas](<../continuous-random-variables/>).

Dada uma variável aleatória \(X\), sua média, também chamada de **valor esperado** ou esperança matemática, é definida como a quantidade \(\mu = E[X]\). Ela expressa o valor médio de longo prazo que a variável aleatória produziria se o mesmo processo aleatório fosse repetido indefinidamente sob as mesmas condições.

Conceitualmente, ela marca o ponto de equilíbrio da distribuição, o nível em torno do qual os resultados possíveis tendem a se concentrar.


No caso das [variáveis aleatórias discretas](<../discrete-random-variables>), a média é definida como:

\[\mu = E(X) = \sum_x x f(x) \]

onde \(x\) representa os possíveis valores que a variável aleatória \(X\) pode assumir, e \(f(x)\) é a probabilidade associada a cada valor de \(x\).


No caso das variáveis aleatórias contínuas, a média é definida como:

\[\mu = E(X) = \int_{-\infty}^{+\infty} x f(x) dx \]

onde \(f(x)\) é a função densidade de probabilidade da variável aleatória \(X\), e a [integral](<..definite-integrals/>) soma as contribuições de todos os valores possíveis de \(x\) ao longo de toda a reta real.

##### Em ambos os casos, a média é obtida a partir da própria distribuição de probabilidade. Em vez de ser calculada a partir de um conjunto limitado de pontos de dados, ela reflete o equilíbrio de todos os resultados possíveis de \(X\), cada um contribuindo proporcionalmente à sua probabilidade de ocorrência.

## Propriedades do valor esperado de uma variável aleatória

O valor esperado possui várias propriedades fundamentais que decorrem de sua definição e são válidas tanto para variáveis aleatórias discretas quanto contínuas. A propriedade de monotonicidade afirma que, se uma variável aleatória é sempre maior ou igual a outra para todo resultado possível, então a mesma relação vale para seus valores esperados. Em outras palavras, se para todos os resultados \( \omega \) temos \( X(\omega) \ge Y(\omega) \), segue que  
\[E(X) \ge E(Y) \] Isso expressa a ideia de que a esperança preserva a ordem: a média de uma quantidade maior não pode ser menor que a média de uma quantidade menor.


A linearidade em relação a constantes indica como a esperança reage a um multiplicador constante. Quando uma variável aleatória \( X \) é multiplicada por uma constante real \( c \), o valor esperado é multiplicado pelo mesmo fator, ou seja,  
\[E(cX) = c\,E(X) \] Isso reflete o fato de que multiplicar todos os valores possíveis de \( X \) pela mesma constante simplesmente estica ou comprime sua distribuição, sem alterar as relações proporcionais subjacentes.


Por fim, a propriedade de aditividade estabelece que o valor esperado da soma de duas variáveis aleatórias é igual à soma de suas esperanças individuais:  
\[E(X + Y) = E(X) + E(Y) \] Esse resultado é particularmente importante porque vale independentemente de as variáveis serem independentes ou não.

## Esperança para variáveis conjuntamente distribuídas

O conceito de média, ou valor esperado, também pode ser estendido a funções de duas variáveis aleatórias \(X\) e \(Y\) que seguem uma distribuição de probabilidade conjunta \(f(x, y)\). Nesse caso, podemos calcular o valor esperado de uma nova variável \(g(X, Y)\), definida em termos de \(X\) e \(Y\).

Para variáveis aleatórias discretas, o valor esperado é dado por:

\[\mu_{g(X,Y)} = E[g(X,Y)] = \sum_x \sum_y g(x, y) f(x, y) \]

Para variáveis aleatórias contínuas, a expressão se torna:

\[\mu_{g(X,Y)} = E[g(X,Y)] = \int_{-\infty}^{+\infty} \int_{-\infty}^{+\infty} g(x, y) f(x, y) dx dy \]

Em ambas as formas, a média representa a média ponderada da função \(g(X, Y)\), onde os pesos são fornecidos pela distribuição de probabilidade conjunta de \(X\) e \(Y\).

## Exemplo 1

Considere uma variável aleatória discreta \(X\) que representa o número de itens defeituosos encontrados em uma amostra aleatória de dois produtos retirados de um lote em que 10% de todos os itens são defeituosos. Cada item pode ser defeituoso (D) ou não defeituoso (N), e a probabilidade de defeito é a mesma para cada retirada.

Os valores possíveis de \(X\) são 0, 1 e 2, correspondendo ao número de itens defeituosos na amostra. Supondo independência entre as retiradas, a distribuição de probabilidade é:

\(x\)| 0| 1| 2  
---|---|---|---  
\(f(x)\)| \(0,9^2\)| \(2 \cdot 0,1 \cdot 0,9\)| \(0,1^2\)  
\(f(x)\)| 0,81| 0,18| 0,01  
  
Usando a fórmula da média de uma variável aleatória discreta

\[\mu = E(X) = \sum_x x f(x) \]

obtemos:

\[\begin{align} \mu = E(X) &= 0 \cdot 0,81 + 1 \cdot 0,18 + 2 \cdot 0,01 \\\\[6pt] &= 0 + 0,18 + 0,02 \\\\[6pt] &= 0,20 \end{align} \]

O número esperado de itens defeituosos na amostra de dois produtos é, portanto, 0,2. Isso significa que, em média, espera-se um item defeituoso a cada cinco amostras de dois produtos retirados sob as mesmas condições.

## Exemplo 2

Consideremos agora um exemplo que envolve o caso contínuo, em que a variável aleatória pode assumir infinitos valores dentro de um dado intervalo. Estudaremos a vida útil, medida em horas, de uma lâmpada, supondo que vidas úteis mais longas são mais prováveis que as mais curtas. A variável aleatória \( X \) representa a vida útil de uma lâmpada, e sua [função densidade de probabilidade](<../continuous-random-variables/>) é definida como:

\[f(x) = \begin{cases} \dfrac{2x}{25^2} & 0 \le x \le 25 \\\\[6pt] 0 & \text{caso contrário} \end{cases} \]

O valor esperado, ou média, representa a vida útil média teórica da lâmpada.  
Para uma variável aleatória contínua, ele é definido como:

\[\mu = E(X) = \int_{-\infty}^{+\infty} x f(x)\,dx \]

Como a densidade é zero fora do intervalo \([0,25]\), isso se simplifica para:

\[\mu = \int_0^{25} x \cdot \frac{2x}{25^2}\,dx \]

Essa expressão calcula a média ponderada de todas as vidas úteis possíveis, em que cada valor \( x \) é ponderado por sua probabilidade de acordo com \( f(x) \).


Podemos agora calcular a integral:

\[\mu = \frac{2}{25^2} \int_0^{25} x^2\,dx \]

Vamos nos concentrar na integral, que pode ser resolvida diretamente. Temos:

\[\int_0^{25} x^2\,dx = \frac{25^3}{3} = \frac{15625}{3} \]

De fato, integrando \( x^2 \), obtemos sua primitiva \( \tfrac{1}{3}x^3 \). Calculando-a nos limites de 0 a 25, obtemos:

\[\frac{1}{3} \cdot 25^3 - \frac{1}{3} \cdot 0^3 = \frac{25^3}{3} \]

que representa o valor da integral definida.


Substituindo esse resultado, obtemos:

\[\mu = \frac{2}{625} \cdot \frac{15625}{3} = \frac{50}{3} \]

Portanto, a vida útil média da lâmpada é:

\[\mu = \frac{50}{3} \approx 16,67 \text{ horas} \]
