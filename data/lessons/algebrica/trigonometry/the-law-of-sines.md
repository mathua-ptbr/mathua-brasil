# A Lei dos senos


## Definição

A lei dos senos afirma que, em qualquer triângulo, a razão entre o comprimento de um lado e o seno do ângulo oposto a ele é a mesma para os três lados. Para um triângulo com lados \(a, b, c\) opostos aos ângulos \(\alpha, \beta, \gamma\), respectivamente, essa razão comum é igual ao dobro do raio \(r\) da circunferência circunscrita:

\[
\frac{a}{\sin \alpha} = \frac{b}{\sin \beta} = \frac{c}{\sin \gamma} = 2r
\]

A quantidade \(2r\) é o diâmetro da circunferência circunscrita, isto é, a única circunferência que passa pelos três vértices do triângulo.

![Lei dos senos com circunferência circunscrita](svg/law-of-sines.svg)

A lei dos senos é particularmente útil quando alguns lados ou ângulos de um triângulo são conhecidos e os demais devem ser determinados, pois cada incógnita pode ser obtida por meio de uma proporção simples.


Para estabelecer a igualdade das três razões, considere a altura \(h\) traçada do vértice oposto ao lado \(c\) até o próprio lado \(c\). Pela definição da função seno aplicada aos ângulos \(\alpha\) e \(\beta\), tem-se \(\sin(\alpha) = h/b\) e \(\sin(\beta) = h/a\), de onde \(b\sin(\alpha) = h = a\sin(\beta)\). Dividindo ambos os lados por \(\sin(\alpha)\sin(\beta)\), obtém-se:

\[
\frac{a}{\sin(\alpha)} = \frac{b}{\sin(\beta)}
\]

Um argumento idêntico aplicado à altura traçada do vértice oposto ao lado \(a\) fornece \(\sin(\beta) = h'/c\) e \(\sin(\gamma) = h'/b\) e, portanto:

\[
\frac{b}{\sin(\beta)} = \frac{c}{\sin(\gamma)}
\]

Como a primeira razão é igual à segunda e a segunda é igual à terceira, as três são iguais.

Para ver por que o valor comum é \(2r\), observe que, quando o triângulo está inscrito em sua circunferência circunscrita de raio \(r\), o teorema do ângulo inscrito implica que a corda de comprimento \(a\) subtende um ângulo central de \(2\alpha\). A relação entre uma corda e o raio da circunferência fornece então \(a = 2r\sin(\alpha)\), de onde \(a/\sin(\alpha) = 2r\). O mesmo vale para os outros dois lados, por simetria.

> A lei dos senos é frequentemente usada em conjunto com a lei dos cossenos, que oferece uma abordagem complementar para resolver triângulos quando diferentes combinações de lados e ângulos são conhecidas.


## Exemplo 1

Considere um triângulo em que \(\alpha = 40^\circ\), \(\beta = 65^\circ\) e \(a = 10\). O objetivo é determinar o comprimento do lado \(b\), que é oposto a \(\beta.\) Como os ângulos internos de qualquer triângulo somam \(180^\circ\), o terceiro ângulo é \(\gamma = 180^\circ - 40^\circ - 65^\circ = 75^\circ\). Aplicando a lei dos senos ao par que envolve \(a\) e \(b\), obtém-se:

\[
\frac{10}{\sin 40^\circ} = \frac{b}{\sin 65^\circ}
\]

Multiplicando ambos os lados por \(\sin 65^\circ\), isola-se \(b\):

\[
b = \frac{10 \cdot \sin 65^\circ}{\sin 40^\circ} = \frac{10 \cdot 0,9063}{0,6428} \approx 14,1
\]

O comprimento do lado \(b\) é aproximadamente 14,1 unidades.

## O caso ambíguo

Na configuração Lado-Lado-Ângulo (LLA), em que são dados dois lados \(a\) e \(b\) e um ângulo \(\alpha\) oposto a um deles, a lei dos senos não determina necessariamente um único triângulo. Isolando \(\sin(\beta)\) na proporção, obtém-se:

\[
\sin(\beta) = \frac{b \sin(\alpha)}{a}
\]

Como a função seno satisfaz \(\sin(\theta) = \sin(180^\circ - \theta)\) para todo \(\theta \in (0^\circ, 180^\circ)\), esse valor pode corresponder a dois ângulos distintos, \(\beta\) e \(180^\circ - \beta\). Se nenhum, um ou ambos geram um triângulo válido depende das magnitudes relativas de \(a\), \(b\) e da altura traçada do vértice oposto a \(c\). Cada valor candidato de \(\beta\) deve, portanto, ser examinado individualmente para verificar que os ângulos resultantes somam menos de \(180^\circ\) e que todos os lados são positivos.

## Exemplo 2

Considere um triângulo em que \(\alpha = 35^\circ\), \(a = 7\) e \(b = 10\). O objetivo é determinar todos os valores possíveis do ângulo \(\beta\) e, para cada um, o triângulo correspondente. Aplicando a lei dos senos para isolar \(\sin(\beta)\), obtém-se:

\[
\begin{align}
\sin(\beta) &= \frac{b \sin(\alpha)}{a} \\\\[6pt]
&= \frac{10 \cdot \sin 35^\circ}{7} \\\\[6pt]
&= \frac{10 \cdot 0,5736}{7} \\\\[6pt]
&\approx 0,8194
\end{align}
\]

Como \(0 < 0,8194 < 1\), a equação \(\sin(\beta) = 0,8194\) admite duas soluções em \((0^\circ, 180^\circ)\):

\[
\begin{align}
\beta_1 &= \arcsin(0,8194) \approx 55,0^\circ \\\\[6pt]
\beta_2 &= 180^\circ - 55,0^\circ = 125,0^\circ
\end{align}
\]

Cada valor deve ser verificado em relação à restrição de que os três ângulos somam \(180^\circ\). Para \(\beta_1 = 55,0^\circ\), o terceiro ângulo é:
\[\gamma_1 = 180^\circ - 35^\circ - 55^\circ = 90^\circ\]

Esse ângulo é positivo, então o primeiro triângulo é válido. Para \(\beta_2 = 125,0^\circ\), o terceiro ângulo é:
\[\gamma_2 = 180^\circ - 35^\circ - 125^\circ = 20^\circ\]

Esse caso também é positivo, então o segundo triângulo também é válido. Os dois triângulos não são congruentes: o primeiro tem ângulos \(35^\circ, 55^\circ, 90^\circ\) e o segundo tem ângulos \(35^\circ, 125^\circ, 20^\circ\).

Ambos são compatíveis com os dados fornecidos \(\alpha = 35^\circ\), \(a = 7\), \(b = 10\), confirmando que dois triângulos distintos podem satisfazer as mesmas condições iniciais.

## Um critério geométrico para o caso ambíguo

A análise algébrica do caso ambíguo pode ser complementada por um critério geométrico que permite determinar o número de triângulos válidos antes de realizar qualquer cálculo. Dados o ângulo \(\alpha\) e os dois lados \(a\) e \(b\), a quantidade \(b \sin(\alpha)\) coincide com a altura do triângulo medida a partir do vértice oposto ao lado \(c\). Comparar essa altura com o comprimento de \(a\) é suficiente para prever quantos triângulos são compatíveis com os dados fornecidos.

Quatro situações surgem, dependendo do tamanho relativo de \(a\) em relação a \(b \sin(\alpha)\) e \(b\).

+ Quando \(a < b \sin(\alpha)\), o lado \(a\) é curto demais para alcançar a base a partir do vértice de \(\alpha\), e não existe triângulo.
+ Quando \(a = b \sin(\alpha)\), o lado \(a\) coincide com a própria altura, produzindo exatamente um triângulo retângulo com o ângulo reto no vértice oposto a \(c\).
+ Quando \(b \sin(\alpha) < a < b\), o lado \(a\) alcança a base em dois pontos distintos, e dois triângulos não congruentes satisfazem os dados fornecidos.
+ Quando \(a \geq b\), apenas uma das duas posições possíveis gera um triângulo geometricamente consistente, e a configuração é novamente determinada de forma única.

> A expressão \(b \sin(\alpha)\) deve ser lida como a altura traçada do vértice do ângulo \(\alpha\) até a reta que contém o lado \(c\). Essa interpretação torna o critério fácil de memorizar, pois a questão se reduz a saber se \(a\) é menor que essa altura, igual a ela, está entre ela e \(b\), ou é maior que \(b\).


O critério é consistente com o segundo exemplo discutido acima. Com \(\alpha = 35^\circ\) e \(b = 10\), a altura é:

\[
b \sin(\alpha) = 10 \cdot \sin 35^\circ \approx 5,74
\]

Como \(a = 7\) satisfaz \(5,74 < 7 < 10\), a configuração cai no intervalo em que dois triângulos coexistem, que é exatamente o resultado obtido na análise algébrica.
