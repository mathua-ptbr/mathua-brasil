# Tangente e cotangente hiperbólicas

![Gráfico das funções hiperbólicas](svg/hyperbolic-functions.svg)

## Introdução

A tangente e a cotangente hiperbólicas surgem do seno e do cosseno hiperbólicos exatamente da mesma forma que a tangente e a cotangente circulares surgem do seno e do cosseno circulares. Dados o seno e o cosseno hiperbólicos, ambos introduzidos em relação ao ramo direito da hipérbole equilátera:

\[
X^{2} – Y^{2} = 1
\]

A tangente hiperbólica é definida como a razão entre eles, desde que \(\cosh(x)\) não seja zero. Como \(\cosh(x) \geq 1\) para todo \(x\) real, o denominador nunca é zero e, portanto, a tangente hiperbólica está definida em toda a reta real. A cotangente hiperbólica envolve a razão recíproca e exige \(\sinh(x) \neq 0\), o que exclui apenas \(x = 0\).

Uma vez identificado o ponto \(P(\cosh(x), \sinh(x))\) da hipérbole como aquele correspondente a um setor hiperbólico orientado de área \(x/2\), a tangente e a cotangente hiperbólicas podem ser lidas a partir de suas coordenadas. A tangente hiperbólica é a razão entre a coordenada vertical e a horizontal:

\[
\tanh(x) := \frac{\sinh(x)}{\cosh(x)}
\]

> Para tornar a construção mais intuitiva, considere a hipérbole unitária \( x^2 - y^2 = 1 \) e o ponto \( P = (\cosh x, \sinh x) \), associado a um ângulo hiperbólico \( x \). Trace a reta que passa pela origem \( O \) e por \( P \) e considere a reta vertical \( x = 1 \). A interseção delas define o ponto \( T \), que tem coordenadas \( T = (1, \tanh x) \), pois o coeficiente angular da reta \( OP \) é \( \sinh x/ \cosh x = \tanh x \). O segmento vertical que une \( (1,0) \) a \( T \) representa, portanto, geometricamente o comprimento da tangente hiperbólica.


A cotangente hiperbólica é a razão recíproca, isto é, a coordenada horizontal dividida pela vertical:

\[
\coth(x) := \frac{\cosh(x)}{\sinh(x)}
\]

> Como no caso ilustrado acima para a tangente hiperbólica, para tornar a construção mais intuitiva, considere a hipérbole unitária \( x^2 - y^2 = 1 \) e o ponto \( P = (\\cosh x, \\sinh x) \), associado a um ângulo hiperbólico \( x \). Trace a reta que passa pela origem \( O \) e por \( P \) e considere a reta horizontal \( y = 1 \). A interseção delas define o ponto \( S \), que tem coordenadas \( S = (\\coth x, 1) \), pois o coeficiente angular da reta \( OP \) é \( \\sinh x / \\cosh x = \\tanh x \) e, assim, seu recíproco fornece \( \\coth x = \\cosh x / \\sinh x \). O segmento horizontal que une \( (0,1) \) a \( S \) representa, portanto, geometricamente o comprimento da cotangente hiperbólica.


Nessa imagem geométrica, a tangente e a cotangente hiperbólicas medem uma espécie de inclinação do ponto sobre a hipérbole em relação às suas duas coordenadas, em analogia com a maneira como a tangente circular expressa a inclinação do ponto sobre o círculo unitário.

## Identidade hiperbólica fundamental para tangente e cotangente

A tangente e a cotangente hiperbólicas satisfazem uma identidade que decorre diretamente da identidade hiperbólica fundamental. Partindo de:

\[
\cosh^{2}(x) – \sinh^{2}(x) = 1
\]

e dividindo ambos os lados por \(\cosh^{2}(x)\), que é sempre positivo, obtemos a identidade para a tangente hiperbólica:

\[
1 – \tanh^{2}(x) = \frac{1}{\cosh^{2}(x)}
\]

De modo análogo, dividindo a identidade fundamental por \(\sinh^{2}(x)\) para \(x \neq 0\), obtemos a identidade para a cotangente hiperbólica:

\[
\coth^{2}(x) – 1 = \frac{1}{\sinh^{2}(x)}
\]

Ambas as identidades registram uma consequência direta da equação da hipérbole: as coordenadas do ponto \(P\) estão obrigadas a satisfazer \(X^{2} – Y^{2} = 1\), e a divisão por uma ou outra coordenada ao quadrado traduz essa restrição em uma relação envolvendo as funções razão.

## Identidades hiperbólicas

- \[\text{1. } \quad \tanh(x+y) = \frac{\tanh(x) + \tanh(y)}{1 + \tanh(x)\\,\tanh(y)}\]

- \[\text{2. } \quad \tanh(x-y) = \frac{\tanh(x) – \tanh(y)}{1 – \tanh(x)\\,\tanh(y)}\]

- \[\text{3. } \quad \tanh(2x) = \frac{2\\,\tanh(x)}{1 + \tanh^{2}(x)}\]

- \[\text{4. } \quad \coth(x+y) = \frac{1 + \coth(x)\\,\coth(y)}{\coth(x) + \coth(y)}\]

- \[\text{5. } \quad \coth(x-y) = \frac{-1 + \coth(x)\\,\coth(y)}{\coth(x) – \coth(y)}\]

- \[\text{6. } \quad \tanh(x)\\,\coth(x) = 1\]

> As fórmulas de adição e subtração para a tangente e a cotangente hiperbólicas espelham de perto suas correspondentes circulares, mas são governadas pela álgebra da hipérbole equilátera. A última identidade simplesmente afirma que \(\tanh\) e \(\coth\) são funções recíprocas onde ambas estão definidas.

## Expressão analítica da tangente hiperbólica

Usando as expressões analíticas do seno e do cosseno hiperbólicos em termos da função exponencial, podemos escrever diretamente a tangente hiperbólica. Substituindo:

\[ \sinh(x) = \frac{e^{x} – e^{-x}}{2}\]
\[ \cosh(x) = \frac{e^{x} + e^{-x}}{2}\]

na definição \(\tanh(x) = \sinh(x)/\cosh(x)\) e simplificando o fator \(1/2\) que aparece tanto no numerador quanto no denominador, obtemos:

\[
\tanh(x) = \frac{e^{x} – e^{-x}}{e^{x} + e^{-x}}
\]

Uma forma equivalente e frequentemente mais compacta é obtida multiplicando numerador e denominador por \(e^{-x}\):

\[
\tanh(x) = \frac{1 – e^{-2x}}{1 + e^{-2x}}
\]

ou, de modo equivalente, multiplicando por \(e^{x}\):

\[
\tanh(x) = \frac{e^{2x} – 1}{e^{2x} + 1}
\]

As três expressões são equivalentes e cada uma torna evidente um aspecto diferente da função: na primeira forma, o numerador e o denominador são o próprio seno e cosseno hiperbólicos definidos analiticamente. Nas duas últimas, o crescimento exponencial quando \(x \to +\infty\) ou \(x \to -\infty\) torna-se imediatamente visível e, a partir delas, pode-se ler de imediato que a função tende a 1 e a \(-1\), respectivamente.

## Expressão analítica da cotangente hiperbólica

A dedução da expressão analítica da cotangente hiperbólica segue o mesmo padrão. Substituindo as expressões de \(\sinh(x)\) e \(\cosh(x)\) na definição \(\coth(x) = \cosh(x)/\sinh(x)\) e cancelando novamente o fator comum \(1/2\), obtemos:

\[
\coth(x) = \frac{e^{x} + e^{-x}}{e^{x} – e^{-x}}
\]

Como antes, multiplicando numerador e denominador por \(e^{-x}\) ou por \(e^{x}\), obtemos as formas equivalentes:

\[
\coth(x) = \frac{1 + e^{-2x}}{1 – e^{-2x}} = \frac{e^{2x} + 1}{e^{2x} – 1}
\]

As últimas expressões mostram que, para \(x\) positivo grande, a função se aproxima de 1 por cima, enquanto, para \(x\) negativo grande, ela se aproxima de \(-1\) por baixo, com uma assíntota vertical em \(x = 0\) em ambos os casos.

## Funções tangente e cotangente hiperbólicas

A função tangente hiperbólica \(f(x) = \tanh(x)\) está definida para todos os números reais. Diferentemente da tangente circular, ela não tem assíntotas verticais: seu gráfico é uma curva suave e estritamente crescente que passa pela origem com coeficiente angular 1 e permanece limitada para todo \(x\). Quando \(x \to +\infty\), a função se aproxima assintoticamente de 1, enquanto, quando \(x \to -\infty\), ela se aproxima de \(-1\), de modo que a imagem é o intervalo aberto \((-1, 1)\).

- Domínio: \(x \in \mathbb{R}\)
- Imagem: \(y \in (-1, 1)\)
- Periodicidade: não é periódica
- Paridade: ímpar, \(\tanh(-x) = -\tanh(x)\)
- Assíntotas horizontais: \(y = 1\) quando \(x \to +\infty\); \(y = -1\) quando \(x \to -\infty\)


A função cotangente hiperbólica \(f(x) = \coth(x)\) está definida para todo \(x\) real com \(x \neq 0\). Seu gráfico é formado por dois ramos: um para \(x > 0\), em que a função decresce de \(+\infty\) em direção a 1, e outro para \(x < 0\), em que ela cresce de \(-\infty\) em direção a \(-1\). A origem é uma assíntota vertical, e as retas \(y = 1\) e \(y = -1\) são assíntotas horizontais.

- Domínio: \(x \in \mathbb{R},\; x \neq 0\)
- Imagem: \(y \in (-\infty, -1) \cup (1, +\infty)\)
- Periodicidade: não é periódica
- Paridade: ímpar, \(\coth(-x) = -\coth(x)\)
- Assíntota vertical: \(x = 0\)
- Assíntotas horizontais: \(y = 1\) quando \(x \to +\infty\); \(y = -1\) quando \(x \to -\infty\)
## Relação com a tangente e a cotangente circulares

A tangente e a cotangente circulares são definidas como razões entre o seno e o cosseno circulares, que por sua vez surgem da geometria do círculo unitário. Por analogia exata, a tangente e a cotangente hiperbólicas são razões entre o seno e o cosseno hiperbólicos, que surgem da geometria da hipérbole equilátera. Em ambos os contextos, a identidade subjacente que restringe as coordenadas de um ponto da curva propaga-se para uma identidade correspondente das funções razão.

Há, no entanto, uma diferença fundamental entre os dois casos: enquanto a tangente circular é periódica de período \(\pi\) e é ilimitada, a tangente hiperbólica é monótona e limitada entre \(-1\) e 1. De modo semelhante, a cotangente circular tem assíntotas verticais em todos os múltiplos inteiros de \(\pi\), ao passo que a cotangente hiperbólica tem apenas uma, na origem.

> Tanto a tangente circular quanto a hiperbólica medem uma espécie de razão entre coordenadas de um ponto sobre uma curva, uma no círculo unitário e a outra na hipérbole equilátera. O paralelismo estrutural entre as duas famílias de funções é uma das características mais elegantes da análise clássica.
