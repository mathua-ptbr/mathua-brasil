# Integrais definidas


## Área sob uma função: da curva à integral

Considere uma função \( f(x) \) definida em um intervalo fechado \( [a, b] \). A integral definida de \( f(x) \) nesse intervalo representa a área orientada da região limitada pelo gráfico da função, pelo eixo x e pelas retas verticais \( x = a \) e \( x = b \):

\[\int_{a}^{b} f(x) \\, dx\]

Quando \( f(x) \) é contínua em \( [a, b] \), essa região é chamada de trapézio curvilíneo: uma figura plana limitada superiormente pelo gráfico de \( f(x) \), inferiormente pelo eixo x e lateralmente pelas retas verticais \( x = a \) e \( x = b \).

![Img. 1](svg/definite-integrals-1.svg)

Sua área não pode ser determinada pelas fórmulas usuais da geometria elementar, pois um de seus lados é uma curva e não um segmento de reta.

## Aproximação da área por somas de retângulos

A área do trapézio curvilíneo pode ser aproximada dividindo o intervalo \( [a, b] \) em \( n \) subintervalos de mesma largura:

\[\Delta x = \frac{b - a}{n}\]

Em cada subintervalo, a região é aproximada por um retângulo, e a soma das áreas desses retângulos fornece uma estimativa da área total.

![Img. 2](svg/definite-integrals-2.svg)

Denotando por \( m_i \) e \( M_i \), respectivamente, os valores mínimo e máximo de \( f(x) \) no \( i \)-ésimo subintervalo, as somas inferior e superior são definidas como:

\[s_n^{-} = \sum_{i=1}^{n} m_i \\,\Delta x_i \qquad s_n^{+} = \sum_{i=1}^{n} M_i \\,\Delta x_i\]

A soma inferior \( s_n^{-} \) aproxima a área por baixo, e a soma superior \( s_n^{+} \), por cima.

![Img. 3](svg/definite-integrals-3.svg)

À medida que a largura \( \Delta x \) tende a zero, ambas as somas convergem para o mesmo limite. Uma função limitada \( f(x) \) em \( [a, b] \) é dita integrável se:

\[\lim_{\Delta x \to 0} s_n^{-} = \lim_{\Delta x \to 0} s_n^{+} = I\]

Esse limite comum é a integral definida de \( f(x) \) em \( [a, b] \):

\[I = \int_{a}^{b} f(x) \\, dx\]

Essa abordagem, baseada na convergência das somas inferior e superior, é conhecida como definição de Riemann da integral. Os valores \( a \) e \( b \) são chamados de limites inferior e superior de integração, e \( f(x) \) é o integrando. Geometricamente, \( f(x) \) e \( dx \) representam a altura e a base dos retângulos infinitesimais cujas áreas são somadas no limite.

## Cálculo de integrais definidas

Se \( f(x) \) é uma função contínua em \( [a, b] \) e \( F(x) \) é uma primitiva qualquer de \( f(x) \), então:

\[\int_{a}^{b} f(x) \\, dx = F(b) - F(a)\]

- \( F(x) \) satisfaz \( F'(x) = f(x) \) para todo \( x \in [a, b] \).
- \( F(b) \) e \( F(a) \) são os valores da primitiva calculados nos limites superior e inferior de integração, respectivamente.

Essa fórmula é a conclusão do Segundo Teorema Fundamental do Cálculo. O Primeiro Teorema Fundamental estabelece que a função definida pelo acúmulo de área a partir de um ponto fixo é diferenciável, com derivada igual ao integrando original. Especificamente, se:

\[F(x) = \int_a^x f(t) \\, dt\]

então \( F'(x) = f(x) \), o que torna a diferenciação e a integração operações inversas em um sentido preciso. Ambos os resultados são abordados na página dedicada ao Teorema Fundamental do Cálculo.

## Propriedades

Quando os dois extremos de integração coincidem, a integral é nula:

\[\int_{a}^{a} f(x) \\, dx = 0\]

Isso decorre diretamente da definição: se o intervalo não tem largura, não há área a acumular. Inverter os limites de integração muda o sinal da integral:

\[\int_{a}^{b} f(x) \\, dx = -\int_{b}^{a} f(x) \\, dx\]

Isso reflete a natureza orientada da integral definida: percorrer o intervalo no sentido oposto inverte o sinal da área acumulada.

Se \( f(x) = k \) é constante em \( [a, b] \), a região sob o gráfico é um retângulo de altura \( k \) e base \( b - a \):

\[\int_{a}^{b} k \\, dx = k(b - a)\]

Se \( k \) é uma constante, um fator constante pode ser retirado para fora da integral:

\[\int_{a}^{b} k \cdot f(x) \\, dx = k \int_{a}^{b} f(x) \\, dx\]


A integral é aditiva em relação a somas de funções:

\[\int_{a}^{b} \left( f(x) + g(x) \right) \\, dx = \int_{a}^{b} f(x) \\, dx + \int_{a}^{b} g(x) \\, dx\]

Juntas, essas duas propriedades fazem da integral definida um operador linear. A integral também é aditiva em relação a intervalos adjacentes: se \( a \), \( b \) e \( c \) são pontos do domínio de \( f \), então:

\[\int_{a}^{c} f(x) \\, dx = \int_{a}^{b} f(x) \\, dx + \int_{b}^{c} f(x) \\, dx\]

Se \( f(x) \leq g(x) \) para todo \( x \in [a, b] \), então:

\[\int_{a}^{b} f(x) \\, dx \leq \int_{a}^{b} g(x) \\, dx\]

> Isso é conhecido como propriedade de comparação das integrais. Geometricamente, ela afirma que a área sob \( f \) não excede a área sob \( g \) no mesmo intervalo.

## Teorema do Valor Médio para Integrais

Se \( f(x) \) é contínua em \( [a, b] \), então existe pelo menos um ponto \( c \in (a, b) \) tal que:

\[\int_{a}^{b} f(x) \\, dx = f\(c\)(b - a)\]

O valor \( f\(c\) \) é o valor médio da função no intervalo. Geometricamente, existe um retângulo de base \( b - a \) e altura \( f\(c\) \) cuja área é exatamente igual à área sob a curva. O teorema garante a existência de tal ponto sem fornecer um método para localizá-lo. O valor médio de \( f \) em \( [a, b] \) pode ser escrito explicitamente como:

\[f\(c\) = \frac{1}{b - a} \int_{a}^{b} f(x) \\, dx\]

> O Teorema do Valor Médio para Integrais é a contraparte integral do Teorema do Valor Médio de Lagrange. Enquanto este último garante um ponto em que a taxa de variação instantânea é igual à taxa de variação média, esse teorema garante um ponto em que o valor da função é igual ao valor médio no intervalo.

## Exemplo 1

Calcule a seguinte integral definida:

\[\int_{0}^{3} (3x - x^2) \\, dx\]

Aplicando a linearidade e retirando o fator constante para fora da primeira integral, obtemos:

\[3\int_{0}^{3} x \\, dx - \int_{0}^{3} x^2 \\, dx\]

Calculando a primitiva de cada termo:

\[F(x) = \frac{3x^2}{2} - \frac{x^3}{3}\]

Calculando \( F(3) - F(0) \):

\[\begin{align}
F(3) - F(0) &= \left( \frac{3 \cdot 9}{2} - \frac{27}{3} \right) - \left( \frac{3 \cdot 0}{2} - \frac{0}{3} \right) \\\\[6pt]
&= \frac{27}{2} - 9 \\\\[6pt]
&= \frac{27 - 18}{2} \\\\[6pt]
&= \frac{9}{2}
\end{align}\]

> Para um tratamento sistemático das primitivas e de suas propriedades, consulte a página sobre integrais indefinidas.

A área da região limitada pelo gráfico de \( f(x) = 3x - x^2 \) e pelo eixo x em \( [0, 3] \) é igual a:

\[ \dfrac{9}{2} \]

> Este é apenas um exemplo simples que mostra, de modo geral, o procedimento para calcular integrais definidas. Muitas vezes, as integrais não são tão diretas de calcular, e é necessário recorrer a outros métodos de resolução, como substituição e integração por partes.

## Exemplo 2

Calcule a seguinte integral definida:

\[\int_{0}^{\pi} (x + \sin x) \\, dx\]

> Este exemplo combina um termo polinomial com uma função trigonométrica. Para uma revisão das primitivas relevantes, consulte a página sobre integrais de funções trigonométricas.


Aplicando a linearidade:

\[\int_{0}^{\pi} x \\, dx + \int_{0}^{\pi} \sin x \\, dx\]

Calculando a primitiva de cada termo:

\[F(x) = \frac{x^2}{2} - \cos x\]

Calculando \( F(\pi) - F(0) \):

\[\begin{align}
F(\pi) - F(0) &= \left( \frac{\pi^2}{2} - \cos\pi \right) - \left( \frac{0}{2} - \cos 0 \right) \\\\[6pt]
&= \left( \frac{\pi^2}{2} + 1 \right) - (0 - 1) \\\\[6pt]
&= \frac{\pi^2}{2} + 2
\end{align}\]

A área da região limitada pelo gráfico de \( f(x) = x + \sin x \) e pelo eixo x em \( [0, \pi] \) é igual a:

\[
\frac{\pi^2}{2} + 2
\]

## Tratamento de integrais definidas com áreas positivas e negativas

A interpretação da integral definida como área vale quando \( f(x) \geq 0 \) em todo o \( [a, b] \). Quando \( f(x) \) muda de sinal dentro do intervalo, a integral atribui um valor negativo às porções da região que ficam abaixo do eixo x, de modo que o resultado é uma área orientada e não uma área geométrica.

![Img. 4](svg/definite-integrals-4.svg)

O intervalo \( [a, b] \) deve ser dividido em subintervalos nos quais \( f(x) \) mantém sinal constante. Se \( f(x) > 0 \) em \( [a, c] \) e \( f(x) < 0 \) em \( [c, b] \), a integral em cada subintervalo é calculada separadamente e os resultados são combinados algebricamente:

\[\int_{a}^{b} f(x) \\, dx = \int_{a}^{c} f(x) \\, dx + \int_{c}^{b} f(x) \\, dx\]

Para uma função par, a simetria em relação ao eixo y implica que as contribuições de \( [-a, 0] \) e \( [0, a] \) são iguais, logo:

\[\int_{-a}^{a} f(x) \\, dx = 2\int_{0}^{a} f(x) \\, dx\]

![Img. 5](svg/definite-integrals-5.svg)

Para uma função ímpar, a simetria em relação à origem implica que as contribuições de \( [-a, 0] \) e \( [0, a] \) são iguais em módulo, mas de sinais opostos, logo:

\[\int_{-a}^{a} f(x) \\, dx = 0\]

![Img. 6](svg/definite-integrals-6.svg)

Em ambos os casos, a área geométrica delimitada entre o gráfico de \( f(x) \) e o eixo x em \( [-a, a] \) é obtida integrando o valor absoluto da função. Para uma função par, isso coincide com a integral orientada:

\[S = 2\int_{0}^{a} f(x) \\, dx\]

Para uma função ímpar, em que a integral orientada se anula, a área geométrica é:

\[S = 2\int_{0}^{a} |f(x)| \\, dx\]

## Integrais impróprias

Tudo o que foi abordado nesta página pressupõe que o intervalo \( [a, b] \) é finito e que \( f(x) \) permanece limitada em todo ele. Essas condições nem sempre são satisfeitas: é comum encontrar integrais em intervalos ilimitados, ou funções que divergem em algum ponto do domínio.

A integral de Riemann padrão não consegue lidar diretamente com esses casos. A abordagem consiste em substituir o limite problemático por um parâmetro e tomar um limite. Uma integral em um intervalo ilimitado é definida como:

\[\int_{a}^{+\infty} f(x) \\, dx = \lim_{t \to +\infty} \int_{a}^{t} f(x) \\, dx\]

Quando o limite existe e é finito, a integral converge; caso contrário, diverge. Esses casos são tratados na página dedicada às integrais impróprias.

> A integral definida, tal como desenvolvida nesta página, mede área com sinal e fornece uma maneira precisa de calcular quantidades acumuladas. Uma de suas aplicações mais diretas é encontrar a área de regiões limitadas por curvas, um problema que se reduz inteiramente a montar e calcular integrais definidas do tipo estudado aqui. Isso é abordado em detalhes na página dedicada ao cálculo de áreas por integração.
