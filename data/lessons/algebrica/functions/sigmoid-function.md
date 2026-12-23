> Conteúdo adaptado de [Algebrica](https://algebrica.org/sigmoid-function/), CC BY-NC 4.0

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

2

Requer

0

Habilita

Os conceitos a seguir, [Função Exponencial](https://algebrica.org/exponential-function/), [Funções](https://algebrica.org/functions/), são exigidos como pré-requisitos para este verbete.

## Definição

A função sigmoide é uma [função](<../functions/>) de valor real de uma variável real que assume valores estritamente entre 0 e 1, aproximando-se de cada um dos dois extremos de forma [assintótica](<../asymptotes/>). Ela fornece uma aplicação suave da reta real para o intervalo unitário e é amplamente utilizada em análise e em aprendizado de máquina. Sua definição é a seguinte:

\[\sigma(x) = \frac{1}{1 + e^{-x}} \]

A função sigmoide pode ser escrita em formas equivalentes que às vezes são mais convenientes para o cálculo ou para estabelecer certas propriedades. Uma dessas formas é obtida multiplicando numerador e denominador por \(e^x\):

\[\sigma(x) = \frac{e^x}{e^x + 1} \]

Essa expressão é inteiramente equivalente à definição original e pode simplificar certas manipulações algébricas.

![Função sigmoide.](/diagrams/algebrica/sigmoid-function.png)

  * O [domínio](<../determining-the-domain-of-a-function/>) é \(\mathbb{R}\), enquanto a imagem é o intervalo aberto \((0,1)\).
  * A função é estritamente crescente em \(\mathbb{R}\), pois sua [derivada](<../derivatives/>) é sempre positiva, e é, portanto, bijetora de \(\mathbb{R}\) sobre \((0,1)\).
  * A função não tem extremos locais e tem exatamente um [ponto de inflexão](<../maximum-minimum-and-inflection-points/>) em \((0, \frac{1}{2})\).
  * Os [limites](<../limits/>) no infinito são os seguintes: \[\lim_{x \to -\infty} \sigma(x) = 0\] \[\lim_{x \to +\infty} \sigma(x) = 1\]


> A curva em forma de S reflete o comportamento da função: crescimento lento para valores muito negativos de \(x\), uma transição rápida em uma vizinhança da origem e saturação para valores muito positivos.

## Propriedades da função sigmoide

As propriedades a seguir caracterizam a função sigmoide analiticamente e justificam seu uso generalizado tanto em análise matemática quanto em aplicações. A função satisfaz a seguinte relação de simetria em relação à origem:

\[\sigma(-x) = 1 - \sigma(x) \]

Essa identidade, que pode ser verificada por substituição direta, implica que o gráfico de \(\sigma\) é simétrico em relação ao ponto:

\[\left(0,\, \frac{1}{2}\right)\]

O valor da função na origem é:

\[\sigma(0) = \frac{1}{1 + e^{0}} = \frac{1}{2} \]

Os limites nos extremos da reta real são os seguintes:

\[\lim_{x \to -\infty} \sigma(x) = 0\] \[\lim_{x \to +\infty} \sigma(x) = 1\]

As retas \(y = 0\) e \(y = 1\) são, portanto, [assíntotas horizontais](<../asymptotes/>) do gráfico.

## Derivada da função sigmoide

Uma das propriedades mais notáveis da função sigmoide é que sua derivada pode ser expressa de forma notavelmente compacta em termos da própria função. A primeira derivada é a seguinte:

\[\sigma'(x) = \sigma(x)\,\bigl(1 - \sigma(x)\bigr) \]

Para verificar essa identidade, pode-se proceder por cálculo direto. Escrevendo \(\sigma(x) = (1 + e^{-x})^{-1}\) e aplicando a regra da cadeia, obtém-se o seguinte:

\[\sigma'(x) = \frac{e^{-x}}{(1 + e^{-x})^2} \]

Observando que o numerador pode ser escrito como \((1 + e^{-x}) - 1\), a expressão se separa no produto:

\[\begin{align} \sigma'(x) &= \frac{1}{1 + e^{-x}} \cdot \frac{e^{-x}}{1 + e^{-x}} \\\\[6pt] &= \sigma(x)\,\bigl(1 - \sigma(x)\bigr) \end{align} \]

Como \(\sigma(x) \in (0, 1)\) para todo \(x \in \mathbb{R}\), a derivada é sempre estritamente positiva, confirmando que a função é [estritamente crescente](<../increasing-and-decreasing-functions/>). O valor máximo da derivada é atingido em \(x = 0\), onde \(\sigma'(0) = 1/4\).

## Segunda derivada e concavidade

A segunda derivada da função sigmoide é obtida derivando a expressão: \[\sigma'(x) = \sigma(x)\,(1 - \sigma(x))\]

Aplicando a regra do produto e substituindo a expressão de \(\sigma'(x)\), obtém-se o seguinte:

\[\begin{align} \sigma'‘(x) &= \sigma'(x),(1 - \sigma(x)) - \sigma(x)\,\sigma'(x) \\\\[6pt] &= \sigma'(x)\,(1 - 2\sigma(x)) \\\\[6pt] &= \sigma(x)\,(1 - \sigma(x))\,(1 - 2\sigma(x)) \end{align} \]

O sinal de \(\sigma''(x)\) é determinado inteiramente pelo fator \(1 - 2\sigma(x)\), pois \(\sigma(x)(1 - \sigma(x)) > 0\) para todo \(x \in \mathbb{R}\). Como \(\sigma\) é estritamente crescente e \(\sigma(0) = \tfrac{1}{2}\), o fator \(1 - 2\sigma(x)\) é positivo para \(x < 0\) e negativo para \(x > 0\).

![](/diagrams/algebrica/sigmoid-function-second-derivative-1-1024x558.png)

Segue-se que a função é côncava para cima em \((-\infty, 0)\) e côncava para baixo em \((0, +\infty)\). O ponto \(x = 0\) é, portanto, um ponto de inflexão, no qual \(\sigma''(0) = 0\) e a concavidade muda de sinal.

## Relação com a função logística

A função sigmoide coincide com o caso especial da função logística em que a taxa de crescimento é igual a 1 e o ponto de inflexão está localizado na origem. A forma geral da função logística é a seguinte:

\[f(x) = \frac{L}{1 + e^{-k(x - x_0)}} \]

Nessa expressão, \(L\) denota o valor assintótico superior, \(k\) a taxa de crescimento e \(x_0\) o ponto de inflexão. A função sigmoide padrão corresponde à escolha \(L = 1\), \(k = 1\) e \(x_0 = 0\).

## Relação com a tangente hiperbólica

A função sigmoide está intimamente relacionada à [tangente hiperbólica](<../hyperbolic-tangent-and-cotangent/>) \(\tanh.\) Vale a seguinte identidade:

\[\sigma(x) = \frac{1 + \tanh\\!\left(\dfrac{x}{2}\right)}{2} \]

Uma forma equivalente é a seguinte:

\[\tanh(x) = 2\,\sigma(2x) - 1 \]

Essa relação mostra que as duas funções diferem essencialmente por uma translação vertical e uma reescalagem. Enquanto a sigmoide aplica \(\mathbb{R}\) no intervalo \((0, 1)\), a tangente hiperbólica aplica \(\mathbb{R}\) no intervalo \((-1, 1)\). Ambas as funções exibem a mesma curva em forma de S e o mesmo tipo de saturação nos extremos.

## Inversa da função sigmoide

Como a função sigmoide é estritamente monótona, ela admite uma função inversa definida em \((0, 1)\). Essa inversa é conhecida como função logit, e sua expressão é a seguinte:

\[\sigma^{-1}(p) = \ln\\!\left(\frac{p}{1-p}\right) \]

O argumento do [logaritmo](<../logarithms/>) é chamado de razão de chances. A função logit, portanto, aplica uma probabilidade \(p \in (0,1)\) no valor real correspondente na escala log-odds.

## Exemplo

Considere o problema de calcular o valor da função sigmoide em \(x = 2\) e verificar que sua derivada nesse ponto é consistente com a fórmula \(\sigma'(x) = \sigma(x)(1 - \sigma(x))\). O valor da função é o seguinte:

\[\sigma(2) = \frac{1}{1 + e^{-2}} \]

Como \(e^{-2} \approx 0,1353\), obtém-se:

\[\sigma(2) \approx \frac{1}{1,1353} \approx 0,8808 \]

Aplicando a fórmula da derivada, o valor de \(\sigma'(2)\) é o seguinte:

\[\sigma'(2) = \sigma(2),\bigl(1 - \sigma(2)\bigr) \approx 0,8808 \cdot 0,1192 \approx 0,1050 \]

O valor da derivada da função sigmoide em \(x = 2\) é, portanto, aproximadamente 0,1050, confirmando tanto a fórmula quanto o fato de que a função cresce muito lentamente nessa região, tendo já se aproximado da saturação.
