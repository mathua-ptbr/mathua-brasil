> Conteúdo adaptado de [Algebrica](https://algebrica.org/limits/), CC BY-NC 4.0

## Compreendendo os limites no cálculo

O conceito de **limite** é fundamental na matemática. Intuitivamente, o limite de uma [função](<../functions>) \( f(x) \) quando \( x \) se aproxima de um ponto \( x_0 \) permite analisar o comportamento da função à medida que os valores de \( x \) se aproximam arbitrariamente de \( x_0 \).

Uma vizinhança de \( x \) refere-se a um intervalo constituído por todos os pontos suficientemente próximos de \( x \). Mais formalmente, uma vizinhança de \( x \) é qualquer intervalo aberto \( (x - \delta, x + \delta) \) em que \( \delta > 0 \). Esse conceito é essencial para definir limites e compreender o comportamento das funções à medida que se aproximam de um determinado ponto.

![](/diagrams/algebrica/limits-1.png)

Quanto menor a vizinhança, mais próximos os pontos estão de \( x \). Em outras palavras, à medida que o intervalo \( (x - \delta, x + \delta) \) se estreita (com \( \delta \) tendendo a zero), a distância entre os pontos dentro da vizinhança e \( x \) diminui.

## Definição

Suponha que temos uma função \( f(x \) cujo comportamento desejamos estudar quando \( x \) se aproxima do ponto \( x_0 \). Dizemos que, quando \( x \) tende a \( x_0 \), a função \( f(x) \) tem limite \( \ell \), e escrevemos:

\[\lim_{x \to x_0} f(x) = \ell \]

Formalmente, essa afirmação assegura que, para toda tolerância \( \varepsilon > 0 \), existe uma distância correspondente \( \delta > 0 \) tal que, sempre que:

\[0 < |x - x_0| < \delta \]

segue-se que:

\[|f(x) - \ell| < \varepsilon \]

Em outras palavras, para toda vizinhança de \( \ell \), existe uma vizinhança suficientemente pequena de \( x_0 \) tal que todos os valores correspondentes da função permanecem dentro dessa vizinhança. Essa definição formal articula com precisão o conceito intuitivo de que o limite representa o valor para o qual \( f(x) \) se aproxima à medida que \( x \) se torna arbitrariamente próximo de \( x_0 \).


Quando a definição de limite se aplica apenas a uma vizinhança à direita ou a uma vizinhança à esquerda de \( x_0 \), referimo-nos a esses como limite lateral à direita e limite lateral à esquerda, respectivamente. Eles são representados da seguinte forma:

\[\lim_{x \to x_0^+} f(x) \quad \text{e} \quad \lim_{x \to x_0^-} f(x) \]

## Assíntotas e limites infinitos

Em geral, o valor de \( x \) em um limite pode se aproximar de um número real \( x_0 \) ou de \( \pm \infty \).

\[\lim_{x \to x_0} f(x) = \ell \quad \text{ou} \quad \lim_{x \to x_0} f(x) = \pm \infty \]

Além disso, o valor do próprio limite pode ser um número finito ou \( \pm \infty \).

\[\lim_{x \to \pm \infty} f(x) = \ell \quad \text{ou} \quad \lim_{x \to \pm \infty} f(x) = \pm \infty \]


Quando o limite de \( f(x) \) existe e tende a \(\pm \infty\) à medida que \( x \) se aproxima de um número real finito, o comportamento da função pode se assemelhar ao padrão simplificado mostrado na figura. A reta \( x = k \) é chamada de **assíntota vertical**:

![](/diagrams/algebrica/limits-2.png)

No exemplo, temos o caso em que os limites laterais à direita e à esquerda de \( f(x) \) são, respectivamente:

\[\lim_{x \to x_0^+} f(x) = - \infty \quad \text{e} \quad \lim_{x \to x_0^-} f(x) = + \infty \]


Quando o limite de \( f(x) \) existe e se aproxima de um valor finito \( L \) à medida que \( x \) tende a \( \pm \infty \), o comportamento da função pode se assemelhar ao padrão simplificado mostrado na figura. A reta \( y = L \) é chamada de **assíntota horizontal**:

![](/diagrams/algebrica/limits-3.png)

No exemplo, temos o caso em que os limites laterais à direita e à esquerda de \( f(x) \) são, respectivamente:

\[\lim_{x \to +\infty} f(x) = L \quad \text{e} \quad \lim_{x \to -\infty} f(x) = L \]

##### Uma assíntota é definida como uma reta da qual o gráfico de uma função se aproxima arbitrariamente à medida que o valor de \( x \) ou de \( y \) aumenta ou diminui sem limite. Consequentemente, a distância entre a curva e a assíntota tende a zero à medida que o gráfico se estende em direção aos extremos do plano cartesiano.

## Condições para a existência do limite e continuidade

Quando os limites laterais à esquerda e à direita de uma função existem e são finitos, mas têm valores diferentes com \( \ell_1 \neq \ell_2 \), temos:

\[\begin{cases} \lim\limits_{x \to x_0^-} f(x) = \ell_1 \in \mathbb{R} \\\\[0.5em] \lim\limits_{x \to x_0^+} f(x) = \ell_2 \in \mathbb{R} \end{cases} \implies \nexists \lim\limits_{x \to x_0} f(x) \]

Nesse cenário, o limite de \( f(x) \) quando \( x \) se aproxima de \( x_0 \) não existe, pois a função se aproxima de dois valores distintos dependendo da direção de aproximação. No entanto, o limite lateral à esquerda e o limite lateral à direita estão bem definidos e são finitos quando considerados separadamente.


De acordo com o Teorema da Unicidade do Limite, se o limite de uma função \( f(x) \) quando \( x \) se aproxima de \( x_0 \) existe, seja finito ou infinito, tal limite é único. Essa afirmação pode ser representada formalmente como:

\[\lim_{x \to x_0} f(x) = \ell \in \overline{\mathbb{R}} \implies \ell \text{ é único} \]

O teorema garante que, se um limite existe, não pode haver dois valores diferentes que satisfaçam a definição de limite para a mesma função e o mesmo ponto.


O conceito de limite é fundamental para introduzir e definir o conceito de função [contínua](<../continuous-functions/>). Uma função \( y = f(x) \) é dita contínua em um ponto \( x_0 \) se o limite da função quando \( x \) se aproxima de \( x_0 \) existe e é igual ao valor da função nesse ponto. Formalmente, isso é expresso como:

\[\lim_{x \to x_0} f(x) = f(x_0) \]

## Propriedades

As propriedades dos limites a seguir são particularmente úteis para realizar cálculos e simplificar expressões complexas. Elas estabelecem as regras fundamentais para manipular limites e são essenciais para trabalhar com problemas matemáticos mais avançados.


O limite do produto de uma **constante** por uma função é igual ao produto da constante pelo limite da função, desde que o limite exista.

\[\lim_{x \to x_0} \left( c \, f(x) \right) = c \, \lim_{x \to x_0} f(x) = c \cdot \ell \]

Multiplicar uma função por uma constante não afeta o processo de cálculo do limite, a não ser escalando o resultado por essa constante.


O limite da **soma** algébrica de duas funções é igual à soma de seus limites individuais, desde que ambos os limites existam.

\[\lim_{x \to x_0} \left( f(x) + g(x) \right) = \lim_{x \to x_0} f(x) + \lim_{x \to x_0} g(x) = \ell_1 + \ell_2 \]

Os limites de cada função podem, portanto, ser calculados separadamente e depois somados. Isso é particularmente útil ao trabalhar com [funções polinomiais](<../polynomial-function/>), [funções trigonométricas](<../sine-and-cosine>) e outras expressões matemáticas comuns.


O limite do **produto** de duas funções é igual ao produto de seus limites individuais, desde que ambos os limites existam.

\[\lim\limits_{x \to x_0} \left( f(x) \, g(x) \right) = \lim\limits_{x \to x_0} f(x) \cdot \lim\limits_{x \to x_0} g(x) = \ell_1 \cdot \ell_2 \]


O limite do **quociente** de duas funções é igual ao quociente de seus limites individuais, desde que ambos os limites existam e o limite do denominador não seja zero.

\[\lim\limits_{x \to x_0} \left( \frac{f(x)}{g(x)} \right) = \frac{\lim\limits_{x \to x_0} f(x)}{\lim\limits_{x \to x_0} g(x)} = \frac{\ell_1}{\ell_2} \]

## Quando as propriedades padrão não se aplicam

As propriedades descritas anteriormente são válidas apenas quando todos os limites relevantes existem e são finitos, e o denominador permanece diferente de zero. No entanto, em aplicações práticas, é comum encontrar expressões em que a substituição direta produz um resultado indefinido, como:

\[\dfrac{0}{0} \quad \dfrac{\infty}{\infty} \quad \infty - \infty \]

Tais expressões são classificadas como [formas indeterminadas](<../indeterminate-forms/>). Resolvê-las exige técnicas especializadas que vão além da manipulação algébrica padrão de limites. Um exemplo clássico ilustra esse ponto:

\[\lim_{x \to 0} \frac{\sin x}{x} \]

A substituição direta de \( x = 0 \) resulta em \( \frac{0}{0} \), que é indefinido. A propriedade do quociente de limites não se aplica nesse caso porque o limite do denominador é zero. A resolução de tais expressões exige uma abordagem analítica especializada, conforme detalhado na página referenciada.

## Limites fundamentais de funções elementares

Os limites a seguir caracterizam o comportamento assintótico de funções elementares comuns. Esses limites fornecem ferramentas fundamentais para calcular limites mais complexos e são frequentemente encontrados na análise matemática.


Para a função constante \(f(x) = k\) com \(k \in \mathbb{R}\), temos:

\[\lim_{x \to -\infty} k = k \quad \text{e} \quad \lim_{x \to +\infty} k = k\]


Para a função \( f(x) = x \), temos:

\[\lim_{x \to -\infty} x = -\infty \quad \text{e} \quad \lim_{x \to +\infty} x = +\infty\]


Para a [função exponencial](<../exponential-function/>) de base \( a > 1 \), temos:

\[\lim_{x \to -\infty} a^x = 0 \quad \text{e} \quad \lim_{x \to +\infty} a^x = +\infty\]


Para a função exponencial de base \( 0 < a < 1 \), temos:

\[\lim_{x \to -\infty} a^x = +\infty \quad \text{e} \quad \lim_{x \to +\infty} a^x = 0\]

###### Se a base é maior que 1, a função exponencial cresce sem limite em uma direção e se aproxima de zero na outra. Se a base está estritamente entre 0 e 1, esse comportamento se inverte.


Para a função potência com expoente par, temos:

\[\lim_{x \to -\infty} x^n = +\infty \quad \text{e} \quad \lim_{x \to +\infty} x^n = +\infty\]


Para a função potência com expoente ímpar, temos:

\[\lim_{x \to -\infty} x^n = -\infty \quad \text{e} \quad \lim_{x \to +\infty} x^n = +\infty\]


Para funções raiz com índice par, temos:

\[\lim_{x \to +\infty} \sqrt[n]{x} = +\infty\]

###### Para índices pares, a função raiz é definida apenas para \( x \geq 0 \). Portanto, o limite quando \( x \to -\infty \) não se aplica.


Para funções raiz com índice ímpar, temos:

\[\lim_{x \to +\infty} \sqrt[n]{x} = +\infty \quad \text{e} \quad \lim_{x \to -\infty} \sqrt[n]{x} = -\infty\]


Para a [função logarítmica](<../logarithmic-function>) de base \( a > 1 \), temos:

\[\lim_{x \to 0^+} \log_a x = -\infty \quad \text{e} \quad \lim_{x \to +\infty} \log_a x = +\infty\]


Para a [função logarítmica](<../logarithmic-function>) de base \( 0 < a < 1 \), temos:

\[\lim_{x \to 0^+} \log_a x = +\infty \quad \text{e} \quad \lim_{x \to +\infty} \log_a x = -\infty\]


Para a [função valor absoluto](<../absolute-value-function/>) \( f(x) = |x| \), temos:

\[\lim_{x \to -\infty} |x| = +\infty \quad \text{e} \quad \lim_{x \to +\infty} |x| = +\infty\]


Para a função sinal \( \text{sgn}(x) \), temos:

\[\lim_{x \to -\infty} \text{sgn}(x) = -1 \quad \text{e} \quad \lim_{x \to +\infty} \text{sgn}(x) = 1\]


Ao trabalhar com limites, você usa operações algébricas para combinar, separar e trabalhar com funções de maneira sistemática. Essas regras, como limites de somas, produtos, quocientes, potências e composições, são explicadas com mais detalhes na página sobre a [álgebra dos limites](<../algebra-of-limits/>).

## Referências selecionadas

  * **Harvard University O. Knill**. [Unit 3: Limits](https://people.math.harvard.edu/~knill/teaching/math1a2021/handouts/lecture03.pdf)

  * **University of California, Berkeley A. Vizeff**. [Continuity and Discontinuities](https://math.berkeley.edu/~avizeff/calculus-I-F22/lecture-5.pdf)

  * **University of California, Los Angeles N. Hu**. [Limits of Functions](https://www.math.ucla.edu/~njhu/teaching/math-131a-2024u/notes/10-compact.pdf)

  * **University of California, Berkeley R. Wang**. [Limits](https://math.berkeley.edu/~ruiwang/pdf/104.pdf)

  * **MIT D. Jerison**. [Limits and Continuity](https://ocw.mit.edu/courses/18-01sc-single-variable-calculus-fall-2010/pages/1.-differentiation/part-a-definition-and-basic-rules/session-4-limits-and-continuity/)
