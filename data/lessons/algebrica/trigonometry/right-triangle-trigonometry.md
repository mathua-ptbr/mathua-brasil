# Trigonometria no Triângulo Retângulo


## Compreendendo os lados de um triângulo retângulo

A trigonometria estuda as relações entre ângulos e lados de triângulos, e o triângulo retângulo é onde as funções trigonométricas básicas costumam ser introduzidas: seno, cosseno e tangente. Um triângulo retângulo tem um ângulo interno de exatamente \(90^\circ.\) Os dois lados que se encontram no ângulo reto são os catetos, e o terceiro lado, oposto ao ângulo reto, é a hipotenusa, que é sempre o mais longo dos três. Fixe um ângulo agudo \(\theta\) dentro do triângulo. A hipotenusa não depende da escolha de \(\theta\), mas os dois catetos sim: um fica oposto a \(\theta\), o outro faz fronteira com ele. As funções trigonométricas surgem justamente dessa assimetria, como razões entre pares de lados.

![Trigonometria no triângulo retângulo](svg/right-triangle-trig.svg)

- Hipotenusa \(h\): o lado mais longo, oposto ao ângulo reto.
- Cateto oposto \(y\): o cateto oposto a \(\theta\).
- Cateto adjacente \(x\): o cateto que delimita \(\theta\) junto com a hipotenusa.

Uma observação fundamental é que essas razões dependem apenas de \(\theta\), e não do tamanho do triângulo. Se ampliarmos um triângulo retângulo por qualquer fator, os três lados crescem na mesma proporção, de modo que a razão entre quaisquer dois deles permanece a mesma. Dois triângulos retângulos que compartilham o ângulo agudo \(\theta\) são, portanto, semelhantes, e suas razões correspondentes coincidem. Por essa razão, as funções trigonométricas estão bem definidas como funções apenas do ângulo.

## Método SOH-CAH-TOA

Coloque um triângulo retângulo dentro de um círculo unitário, com o ângulo agudo \(\theta\) na origem do sistema de coordenadas cartesianas e a hipotenusa indo da origem até um ponto do círculo. Nessa configuração, a hipotenusa tem comprimento \(h = 1\), e os dois catetos coincidem com as coordenadas horizontal e vertical desse ponto. As razões que definem as funções trigonométricas ficam especialmente transparentes aqui, porque dividir por \(h = 1\) deixa as próprias coordenadas como os valores do seno e do cosseno.

O nome SOH-CAH-TOA é um mnemônico que codifica as três funções trigonométricas principais como razões de lados: seno é Oposto sobre Hipotenusa, cosseno é Adjacente sobre Hipotenusa, e tangente é Oposto sobre Adjacente. Lendo cada trio da esquerda para a direita, obtém-se a função à esquerda e os dois lados que formam a razão à direita. As três funções recíprocas, cossecante, secante e cotangente, seguem invertendo cada razão.

O grupo SOH fornece o seno do ângulo e seu inverso, a cossecante:

\[
\begin{align}
\sin(\theta) &= \frac{y}{h} \\\\[6pt]
\csc(\theta) &= \frac{h}{y}
\end{align}
\]

> Reorganizando a relação SOH, obtém-se \(y = h \sin(\theta)\), que retorna o comprimento do cateto oposto sempre que o ângulo e a hipotenusa são conhecidos. As relações CAH e TOA podem ser reorganizadas da mesma forma para recuperar qualquer lado que falte a partir das outras duas informações.


O grupo CAH fornece o cosseno e seu inverso, a secante:

\[
\begin{align}
\cos(\theta) &= \frac{x}{h} \\\\[6pt]
\sec(\theta) &= \frac{h}{x}
\end{align}
\]

O grupo TOA fornece a tangente e seu inverso, a cotangente:

\[
\begin{align}
\tan(\theta) &= \frac{y}{x} \\\\[6pt]
\cot(\theta) &= \frac{x}{y}
\end{align}
\]

A tangente também pode ser escrita diretamente em termos do seno e do cosseno, já que \(y/x = (y/h)/(x/h)\). Isso fornece a identidade \(\tan(\theta) = \sin(\theta)/\cos(\theta)\), e, por reciprocidade, \(\cot(\theta) = \cos(\theta)/\sin(\theta)\). As seis funções trigonométricas, portanto, não são independentes entre si: apenas o seno e o cosseno determinam todas as outras.

## A identidade fundamental

O seno e o cosseno de um mesmo ângulo não são grandezas independentes: eles satisfazem a identidade fundamental, que em qualquer triângulo retângulo com ângulo agudo \(\theta\) assume a forma:

\[
\sin^2(\theta) + \cos^2(\theta) = 1
\]

A identidade é consequência direta do teorema de Pitágoras. Partindo de \(x^2 + y^2 = h^2\) e dividindo ambos os lados por \(h^2\), a equação se torna:

\[
\left(\frac{y}{h}\right)^2 + \left(\frac{x}{h}\right)^2 = 1
\]

As duas razões do lado esquerdo coincidem com \(\sin(\theta)\) e \(\cos(\theta)\) pelas relações SOH e CAH, o que fornece a identidade em sua forma padrão. A mesma conclusão segue geometricamente do círculo unitário. Um ponto do círculo tem coordenadas \((\cos(\theta), \sin(\theta))\), e a equação do círculo, \(x^2 + y^2 =1\), é exatamente a identidade fundamental reescrita nessas coordenadas.

## Resolvendo um triângulo retângulo

Um triângulo retângulo fica completamente determinado por quaisquer dois de seus elementos além do próprio ângulo reto, desde que pelo menos um dos dois seja um lado. O ângulo reto fixa a forma a menos de semelhança, e conhecer um lado estabelece a escala geral, de modo que os elementos restantes decorrem de SOH-CAH-TOA junto com a identidade fundamental. Três configurações cobrem todos os casos práticos.

- Dois lados são conhecidos. O terceiro lado decorre do teorema de Pitágoras, e os dois ângulos agudos decorrem de qualquer uma das razões SOH-CAH-TOA.
- Um lado e um ângulo agudo são conhecidos. Os outros dois lados decorrem de SOH-CAH-TOA, e o segundo ângulo agudo é o complemento \(90^\circ - \theta\).
- Dois ângulos são conhecidos. O triângulo fica determinado apenas a menos de semelhança, e uma informação adicional, tipicamente o comprimento de um lado, é necessária para fixar seu tamanho.

A configuração com um lado e um ângulo agudo é a mais comum em aplicações, pois em problemas envolvendo alturas, distâncias e inclinações o ângulo costuma ser medido diretamente e um comprimento é conhecido pela situação. O exemplo abaixo ilustra esse caso.

## Exemplo

Considere um triângulo retângulo em que o cateto oposto ao ângulo agudo \(\theta = 30^\circ\) mede \(y = 5\), e suponha que queremos determinar o comprimento do cateto adjacente \(x\).

Os dois catetos e o ângulo \(\theta\) estão ligados pela relação TOA, que expressa a tangente do ângulo como a razão entre o cateto oposto e o cateto adjacente:

\[
\tan(\theta) = \frac{y}{x}
\]

Substituindo os valores conhecidos, a equação se torna:

\[
\tan(30^\circ) = \frac{5}{x}
\]

Como a incógnita \(x\) aparece no denominador, multiplicamos ambos os lados por \(x\) para trazê-la ao numerador, e depois dividimos por \(\tan(30^\circ)\) para isolá-la à esquerda:

\[
x = \frac{5}{\tan(30^\circ)}
\]

A tangente de \(30^\circ\) é igual a \(1/\sqrt{3}\), então a expressão se simplifica para \(x = 5\sqrt{3}\), que é aproximadamente 8,66. O cateto adjacente mede, portanto, cerca de 8,66 unidades.
