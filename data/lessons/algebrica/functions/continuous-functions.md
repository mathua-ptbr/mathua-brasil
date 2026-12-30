> Conteúdo adaptado de [Algebrica](https://algebrica.org/continuous-functions/), CC BY-NC 4.0

## Função contínua em um ponto

O conceito de continuidade de uma [função](<../functions>) é usado para determinar se a função se comporta de maneira previsível perto de um ponto, sem saltos, buracos ou mudanças abruptas. Formalmente, uma função \( y = f(x) \) é dita contínua em um ponto \( x_0 \) se o seguinte [limite](<../limits>) se verifica:

\[\lim_{x \to x_0} f(x) = f(x_0) \]

Em outras palavras, isso significa que o limite da função quando \( x \) se aproxima de \( x_0 \) existe e é finito, e que esse limite é igual ao valor da função em \( x_0 \). Por exemplo, a função \( f(x) = \sin(x) \) é contínua em todo o \( \mathbb{R} \). Em todo ponto \( x_0 \in \mathbb{R} \), o limite de \( \sin(x) \) quando \( x \to x_0 \) existe, é finito e satisfaz \( \lim_{x \to x_0} \sin(x) = \sin(x_0) \).

![](/diagrams/algebrica/sine-graph.png)

De fato, considere \( x_0 = \frac{\pi}{2} \) como exemplo específico. Temos:

\[\lim_{x \to \frac{\pi}{2}} \sin(x) = \sin\\!\left(\frac{\pi}{2}\right) = 1 \]

A condição de continuidade para a [função seno](<../sine-function/>) é satisfeita em \(x_0\), e o mesmo raciocínio se estende a todos os outros pontos do domínio.


Outra maneira de expressar a continuidade de uma função em um ponto é afirmar que os limites laterais à direita e à esquerda da função nesse ponto existem, são finitos e coincidem com o valor da função. Referindo-se a um ponto genérico \( x_0 \), isso pode ser escrito como:

\[\lim_{x \to x_0^+} f(x) = \lim_{x \to x_0^-} f(x) = f(x_0) \]

Essa condição garante que o gráfico da função não tem quebras ou descontinuidades no ponto \(x_0.\)

> Essa propriedade é evidente no gráfico de \( f(x) = \sin(x) \). Em cada ponto \( x_0 \), a curva se aproxima do mesmo valor tanto pela esquerda quanto pela direita, e esse valor coincide com \( f(x_0) \). O gráfico forma um caminho contínuo e ininterrupto ao longo de toda a reta real, e essa continuidade visual reflete a condição analítica de que os limites laterais da função e seu valor são iguais.

## Exemplo 1

Vamos considerar a [função polinomial](<../polynomial-function/>):

\[f(x) = 3x + 1 \]

Estamos interessados em verificar se essa função é contínua no ponto \( x_0 = 2 \). Para isso, primeiro calculamos o limite da função quando \( x \) se aproxima de 2:

\[\lim_{x \to 2} f(x) = \lim_{x \to 2} (3x + 1) = 3 \cdot 2 + 1 = 7 \]

Em seguida, calculamos a função diretamente no ponto:

\[f(2) = 3 \cdot 2 + 1 = 7 \]

Como a função é um [polinômio](<../polynomials>) do primeiro grau, seu gráfico é uma [reta](<../lines>).

![](/diagrams/algebrica/continuous-functions.png)

O limite existe, é finito e coincide com o valor da função nesse ponto. Portanto, podemos concluir que

\[\lim_{x \to 2} f(x) = f(2) = 7 \]

Isso confirma que a função \( f(x) = 3x + 1 \) é contínua em \( x = 2.\)

> Esse raciocínio se estende a funções polinomiais de grau mais alto. Por exemplo, a função quadrática \( f(x) = x^2 \) tem gráfico [parabólico](<../parabola/>), e para todo ponto \( x_0 \in \mathbb{R} \), o limite existe, é finito e satisfaz \( \lim_{x \to x_0} x^2 = x_0^2 = f(x_0) \).

## Função contínua em um intervalo

Quando consideramos um intervalo em vez de um único ponto, dizemos que uma função \( y = f(x) \) é contínua em um intervalo fechado e limitado \([a, b]\) se a seguinte condição se verifica:

\[\lim_{x \to x_0} f(x) = f(x_0) \quad \forall \, x_0 \in (a, b) \]

Assim como na continuidade em um ponto, a continuidade em um intervalo fechado pode ser expressa em termos de limites laterais nos extremos do intervalo. Especificamente, a função deve satisfazer:

\[\begin{align} \lim_{x \to a^+} f(x) &= f(a) \\\\[6pt] \lim_{x \to b^-} f(x) &= f(b) \end{align} \]

Por exemplo, a função \( f(x) = \sqrt{x} \) definida no intervalo \([0, 4]\) é contínua em todo ponto interior, pois a função raiz quadrada é contínua em \( (0, +\infty) \).

![Exemplo de função contínua.](/diagrams/algebrica/continuity-2.png)

Nos extremos esquerdo e direito, as condições de continuidade lateral são respectivamente satisfeitas: \[\begin{align} \lim_{x \to 0^+} \sqrt{x} &= 0 = f(0) \\\\[6pt] \lim_{x \to 4^-} \sqrt{x} &= 2 = f(4) \end{align} \]

Portanto, todas as três condições de continuidade são atendidas, e \( f(x) = \sqrt{x} \) é contínua em \([0, 4]\).

## Funções contínuas em seu domínio

As seguintes funções são contínuas em seus respectivos [domínios](<../determining-the-domain-of-a-function/>):

  * Funções polinomiais da forma \(P(x) = a_0 + a_1 x + \cdots + a_n x^n.\)
  * [Funções racionais](https://algebrica.org/rational-functions/).
  * A [função exponencial](<../exponential-function>) \( a^x.\)
  * A [função logarítmica ](<../logarithmic-function>)\( \log_a x. \)
  * A [função valor absoluto](<../absolute-value-function>) \( |x|. \)
  * As funções trigonométricas [seno](<../sine-and-cosine>) \( \sin x \), cosseno \( \cos x \) e [tangente](<../tangent-and-cotangent>) \( \tan x \), bem como suas funções inversas.


## Descontinuidade

Uma função que não é contínua em um dado ponto é dita apresentar uma [descontinuidade](<../discontinuities-of-real-functions/>) nesse ponto. Descontinuidades ocorrem quando a estabilidade local proporcionada pela continuidade deixa de valer. Especificamente, isso pode acontecer se a função não estiver definida no ponto, se o limite não existir, ou se o limite existir mas for diferente do valor da função. As descontinuidades são classificadas em três tipos mutuamente exclusivos:

  * Uma descontinuidade removível ocorre quando o limite da função existe e é finito, mas a função ou não está definida no ponto ou seu valor não é igual ao limite.
  * Uma descontinuidade de salto ocorre quando tanto o limite à esquerda quanto o limite à direita existem e são finitos, mas esses limites não são iguais.
  * Uma descontinuidade infinita está presente quando pelo menos um dos limites laterais é infinito, resultando em a função divergir perto do ponto em vez de se aproximar de um valor finito.


> Um único ponto não pode exibir simultaneamente mais de um tipo de descontinuidade.


Vejamos um exemplo de uma função simples que não é contínua: a [função sinal](<../sign-function/>), denotada por \( \operatorname{sign}(x) \). Essa função é definida como:

\[\operatorname{sign}(x) = \begin{cases} -1 & \text{if } x < 0 \\\\[0.5em] \phantom{-}0 & \text{if } x = 0 \\\\[0.5em] \phantom{-}1 & \text{if } x > 0 \end{cases} \]

À primeira vista, pode parecer simples, mas essa função não é contínua em \( x = 0 \). Para ser contínua em um ponto, o limite pela esquerda e o limite pela direita devem existir e ser iguais ao valor da função nesse ponto. Vamos examinar os limites:

  * Quando \( x \to 0^- \), a função se aproxima de \( -1. \)
  * Quando \( x \to 0^+ \), a função se aproxima de 1.


Assim, temos:

\[\begin{align} \lim_{x \to 0^-} \operatorname{sign}(x) &= -1 \\\\[6pt] \lim_{x \to 0^+} \operatorname{sign}(x) &= 1 \end{align} \]

Como os dois limites laterais não são iguais, o limite global quando \( x \to 0 \) não existe. E embora a função esteja definida em \( x = 0 \), não podemos associá-la a um valor de limite. Portanto, a função é descontínua em \( x = 0 \), embora seja contínua em todos os outros pontos de \( \mathbb{R} \setminus \\{0\\} \).

## Propriedades

A soma ou diferença de duas funções contínuas também é contínua. Suponha que \( f \) e \( g \) sejam funções de \( \mathbb{R} \) em \( \mathbb{R} \), e seja \( x_0 \) um ponto pertencente tanto a \( \operatorname{Dom}(f) \) quanto a \( \operatorname{Dom}(g) \), onde ambas as funções são contínuas. Então a função \( f + g \), assim como \( f - g \), é contínua no ponto \( x_0 \). Em outras palavras, se tanto \( f \) quanto \( g \) são contínuas em um ponto \( x_0 \), isto é:

\[\begin{align} \lim_{x \to x_0} f(x) &= f(x_0) \\\\[6pt] \lim_{x \to x_0} g(x) &= g(x_0) \end{align} \]

então a soma \( f + g \) também é contínua em \( x_0 \), ou seja:

\[\lim_{x \to x_0} [f(x) + g(x)] = f(x_0) + g(x_0) \]


O produto de duas funções contínuas é uma função contínua. Sejam \( f, g : \mathbb{R} \to \mathbb{R} \), e seja \( x_0 \in \operatorname{Dom}(f) \cap \operatorname{Dom}(g) \) um ponto onde ambas as funções são contínuas. Então a função produto \( f \cdot g \) é contínua em \( x_0 \). Em outras palavras, se:

\[\begin{align} \lim_{x \to x_0} f(x) &= f(x_0) \\\\[6pt] \lim_{x \to x_0} g(x) &= g(x_0) \end{align} \]

então:

\[\lim_{x \to x_0} [f(x) \cdot g(x)] = f(x_0) \cdot g(x_0) \]


O quociente de duas funções contínuas permanece contínuo, desde que o denominador não se anule. Sejam \( f, g : \mathbb{R} \to \mathbb{R} \), e seja \( x_0 \in \operatorname{Dom}(f) \cap \operatorname{Dom}(g) \) um ponto onde ambas as funções são contínuas, e tal que \( g(x_0) \ne 0 \). Sob essas condições, a função quociente \( f/g \) é contínua em \( x_0 \). Em outras palavras, se temos:

\[\begin{align} \lim_{x \to x_0} f(x) &= f(x_0) \\\\[6pt] \lim_{x \to x_0} g(x) &= g(x_0) \\\\[6pt] g(x_0) &\ne 0 \end{align} \]

então a seguinte igualdade se verifica:

\[\lim_{x \to x_0} \left[ \frac{f(x)}{g(x)} \right] = \frac{f(x_0)}{g(x_0)} \]


A [composição](<../composite-functions/>) de funções contínuas também é uma função contínua. Sejam \( f, g : \mathbb{R} \to \mathbb{R} \), e seja \( x_0 \in \operatorname{Dom}(f) \) um ponto onde \( f \) é contínua. Suponha que \( g \) seja contínua em \( y_0 = f(x_0) \). Então a função composta \( g \circ f \) é contínua em \( x_0 \), ou seja:

\[\lim_{x \to x_0} [g(f(x))] = g\left( \lim_{x \to x_0} f(x) \right) = g(f(x_0)) \]


Se uma função \( f \) é contínua e [estritamente monótona](<../increasing-and-decreasing-functions/>) em um intervalo \( I \subset \mathbb{R} \), então ela é invertível em \( I \), e sua [função inversa](<../inverse-function/>) \( f^{-1} \) permanece contínua em \( f(I) \). Equivalentemente, para qualquer \( y_0 = f(x_0) \), verifica-se:

\[\lim_{y \to y_0} f^{-1}(y) = x_0 \]

A monotonicidade estrita garante que a função não muda de direção, impedindo assim que entradas próximas distintas sejam associadas à mesma saída. Na ausência de monotonicidade, a continuidade por si só é insuficiente para garantir a continuidade da função inversa.

## Da continuidade à continuidade uniforme

A continuidade é uma propriedade local. Em cada ponto \( x_0 \) e para todo \( \varepsilon > 0 \), existe um \( \delta > 0 \), que pode depender de \( x_0 \), tal que

\[|x - x_0| < \delta \to |f(x) - f(x_0)| < \varepsilon \]

O valor de \( \delta \) pode variar de ponto para ponto. Em regiões onde a função cresce rapidamente, valores menores de \( \delta \) são frequentemente necessários.

A [continuidade uniforme](<../uniform-continuity/>) estende esse conceito impondo uma única restrição global. Uma função \( f : A \to \mathbb{R} \) é uniformemente contínua em \( A \) se, para todo \( \varepsilon > 0 \), existe um \( \delta > 0 \) tal que

\[|x - y| < \delta ;\Rightarrow; |f(x) - f(y)| < \varepsilon \quad \forall \, x, y \in A \]

Nesse contexto, \( \delta \) depende apenas de \( \varepsilon \) e é independente dos pontos específicos do domínio. Em geral, temos:

  * A continuidade não implica continuidade uniforme.
  * A continuidade uniforme implica continuidade.


Por exemplo, a função \( f(x) = x^2 \) é contínua em \( \mathbb{R} \), mas não é uniformemente contínua em \( \mathbb{R} \), pois nenhum \( \delta \) único pode regular seu crescimento ao longo de toda a reta real.

Conceito
