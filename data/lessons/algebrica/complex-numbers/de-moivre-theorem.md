# Teorema de De Moivre


## Motivação para o Teorema de De Moivre

Suponha que queiramos calcular a potência de um número complexo \( z \in \mathbb{C} \). A abordagem mais direta é partir de sua forma algébrica e expandir a expressão diretamente. Por exemplo, dado \(z = a + ib\), podemos querer calcular seu quadrado. Temos:

\[
\begin{align}
z^2 &= (a + ib)^2 \\\\[0.5em]
&= a^2 + i2ab - b^2
\end{align}
\]

Embora esse método seja válido, à medida que o expoente aumenta além de três, os cálculos tornam-se cada vez mais trabalhosos e impraticáveis. Expandir potências mais altas algebricamente produz expressões longas e com mais termos, reduzindo a praticidade dessa abordagem. Nessas situações, o Teorema de De Moivre oferece uma solução mais eficiente e elegante.

## O teorema de De Moivre e a notação exponencial para números complexos

O teorema de De Moivre fornece um método para calcular potências e raízes de números complexos, seja na forma trigonométrica ou na forma exponencial. Considere um número complexo \( z \) elevado a uma potência inteira \( n \in \mathbb{Z} \). Isto é,

\[
z^n \quad n \in \mathbb{Z}
\]

Reescreva o número \(z\) na forma trigonométrica:

\[
z = r(\cos\theta + i\sin\theta)
\]

Para qualquer inteiro \( n \), a potência \( z^n \) pode ser calculada elevando o módulo à \( n \)-ésima potência e multiplicando o ângulo por \( n \). O resultado é um novo número complexo na forma polar. Temos:

\[
z^n = r^n \left(\cos(n\theta) + i\sin(n\theta)\right)
\]

Essa identidade vale para todos os inteiros \( n \), incluindo os negativos. Quando \( n \) é um número racional \( n = p/q \), a fórmula ainda se aplica, mas fornece uma das \( q \) raízes distintas; o conjunto completo de raízes exige considerar todos os valores do argumento da forma \( \theta + 2k\pi \) para \( k = 0, 1, \dots, q-1 \).


Agora reescreva o número complexo \( z \) usando a identidade de Euler, na forma exponencial:

\[
e^{i\theta} = \cos\theta + i\sin\theta
\]

Obtemos:

\[
z = re^{i\theta}
\]

Essa formulação nos permite interpretar números complexos de uma maneira profundamente alinhada com a estrutura da exponenciação. Ela também torna o Teorema de De Moivre algo quase automático. Quando elevamos \( z \) a uma potência inteira, simplesmente aplicamos as leis usuais dos expoentes:

\[
z^n = (re^{i\theta})^n = r^n e^{in\theta}
\]

Não há álgebra para expandir, nem identidades trigonométricas para manipular. O módulo é elevado à potência \( n \), e o argumento é multiplicado por \( n \).

## Uma demonstração por indução

O Teorema de De Moivre afirma que, para qualquer inteiro \( n \) e qualquer número complexo \( z = r(\cos\theta + i\sin\theta) \):

\[
z^n = r^n\bigl(\cos(n\theta) + i\sin(n\theta)\bigr)
\]

A fórmula pode ser estabelecida por indução sobre \( n \). O argumento tem duas partes:

+ Verificar o caso base.
+ Mostrar que a validade no passo \( n \) força a validade no passo \( n + 1 \).


Para o caso base, fazendo \( n = 1 \), a fórmula se reduz a \( z = r(\cos\theta + i\sin\theta) \), que é a forma trigonométrica de \( z \) por definição. Para o passo indutivo, suponha que a fórmula valha para algum inteiro \( n \geq 1 \):

\[
z^n = r^n\bigl(\cos(n\theta) + i\sin(n\theta)\bigr)
\]

Multiplicando ambos os lados por \( z = r(\cos\theta + i\sin\theta) \) e expandindo o produto, obtemos:

\[
z^{n+1} = r^{n+1}\Bigl[\bigl(\cos(n\theta)\cos\theta - \sin(n\theta)\sin\theta\bigr) + i\bigl(\sin(n\theta)\cos\theta + \cos(n\theta)\sin\theta\bigr)\Bigr]
\]

As duas expressões entre colchetes são as fórmulas de adição para o cosseno e o seno, respectivamente, e aplicando-as obtemos:

\[
z^{n+1} = r^{n+1}\bigl(\cos\bigl((n+1)\theta\bigr) + i\sin\bigl((n+1)\theta\bigr)\bigr)
\]

A identidade vale no passo \( n + 1 \), o que completa a indução.

## Exemplo 1

Por exemplo, elevar ao quadrado o número complexo \( z = re^{i\theta} \) dá:

\[
z^2 = (re^{i\theta})^2 = r^2 e^{i2\theta}
\]

O resultado é um novo número complexo cujo módulo é \( r^2 \) e cujo argumento é \( 2\theta. \) Em termos geométricos, isso significa que o vetor é esticado por um fator de \( r^2 \) e rotacionado para o dobro de seu ângulo original.


## Exemplo 2

Vamos tentar calcular \( z^4 \) para o número complexo \( z = 2 + 2i \).
Primeiro, determinamos o módulo de \( z \):

\[
|z| = \sqrt{2^2 + 2^2} = \sqrt{8} = 2\sqrt{2}
\]

> O módulo de um número complexo representa sua distância até a origem no plano complexo. Ele é calculado usando o teorema de Pitágoras.


Em seguida, determinamos o argumento de \( z \):

\[
\theta = \arg(z) = \arctan\left(\frac{2}{2}\right) = \frac{\pi}{4}
\]

> O argumento de um número complexo é o ângulo que ele forma com o eixo real positivo, medido no sentido anti-horário. Neste caso, como as partes real e imaginária são iguais, o ângulo é exatamente \( 45^\circ \), ou \( \frac{\pi}{4} \) radianos.


Podemos agora expressar \( z \) na forma exponencial:

\[
z = 2\sqrt{2} \cdot e^{i\frac{\pi}{4}}
\]

Essa forma compacta torna muito mais fácil elevar \( z \) a uma potência, pois podemos aplicar as regras dos expoentes diretamente. Aplicando o Teorema de De Moivre, calculamos:

\[
z^4 = (2\sqrt{2})^4 \cdot e^{i \cdot 4 \cdot \frac{\pi}{4}} = (2\sqrt{2})^4 \cdot e^{i\pi}
\]

Vamos simplificar:

\[
(2\sqrt{2})^4 = (2^1 \cdot 2^{1/2})^4 = 2^6 = 64
\]


Como \(e^{i\pi} = -1\), encontramos:

\[
z^4 = 64 \cdot (-1) = -64
\]

> O mesmo resultado também pode ser obtido expandindo a expressão algebricamente.

Portanto, a quarta potência de \( z = 2 + 2i \) é o número real \( -64 \).

## Deduzindo identidades trigonométricas

Uma das aplicações mais práticas do Teorema de De Moivre é a dedução de fórmulas explícitas para o seno e o cosseno, em particular para \( \cos(n\theta) \) e \( \sin(n\theta) \) em termos de potências de \( \cos\theta \) e \( \sin\theta \). A ideia é direta: expandir o lado esquerdo do teorema usando a fórmula binomial e, em seguida, separar as partes real e imaginária.

Para \( n = 3 \), o teorema dá:

\[
(\cos\theta + i\sin\theta)^3 = \cos(3\theta) + i\sin(3\theta)
\]

Expandindo o lado esquerdo com a fórmula binomial:

\[
(\cos\theta + i\sin\theta)^3 = \cos^3\theta + 3i\cos^2\theta\sin\theta + 3i^2\cos\theta\sin^2\theta + i^3\sin^3\theta
\]

Usando \( i^2 = -1 \) e \( i^3 = -i \):

\[
= \bigl(\cos^3\theta - 3\cos\theta\sin^2\theta\bigr) + i\bigl(3\cos^2\theta\sin\theta - \sin^3\theta\bigr)
\]

Igualando as partes real e imaginária com o lado direito:

\[
\cos(3\theta) = \cos^3\theta - 3\cos\theta\sin^2\theta
\]

\[
\sin(3\theta) = 3\cos^2\theta\sin\theta - \sin^3\theta
\]

Essas são as fórmulas do arco triplo para o cosseno e o seno. Ambas decorrem diretamente de uma única aplicação da expansão binomial, sem necessidade de uso repetido das fórmulas de adição ou de qualquer outro resultado intermediário. O mesmo procedimento se estende a qualquer inteiro \( n \): a expansão binomial de \( (\cos\theta + i\sin\theta)^n \) sempre fornece \( \cos(n\theta) \) como sua parte real e \( \sin(n\theta) \) como sua parte imaginária.

## Encontrando raízes complexas com o teorema de De Moivre

O Teorema de De Moivre não é útil apenas para potências. Ele também nos dá uma maneira limpa e elegante de encontrar as raízes de um número complexo. Suponha que queiramos resolver:

\[
z^n = w
\]

onde \( w \in \mathbb{C} \). Isso significa que estamos procurando todos os números complexos \( z \) tais que, elevando-os à \( n \)-ésima potência, obtemos \( w \). Primeiro, escrevemos \( w \) na forma exponencial. Como o argumento de um número complexo é definido a menos de múltiplos de \( 2\pi \), escrevemos:

\[
w = r e^{i(\theta + 2k\pi)}, \quad k \in \mathbb{Z}
\]

Aplicando o Teorema de De Moivre a \( z^n = w \) e tomando a \( n \)-ésima raiz de ambos os lados, obtemos a fórmula geral para as \( n \)-ésimas raízes:

\[
z_k = \sqrt[n]{r} \cdot e^{i\left(\frac{\theta + 2k\pi}{n}\right)}, \quad \text{para } k = 0, 1, \dots, n - 1
\]

Isso fornece todas as \( n \) raízes complexas distintas. Elas estão sobre uma circunferência de raio \( \sqrt[n]{r} \), igualmente espaçadas por um ângulo de \( \dfrac{2\pi}{n} \). Isso significa que as raízes estão dispostas como os vértices de um polígono regular de \( n \) lados inscrito em uma circunferência de raio \( \sqrt[n]{r} \). No caso das raízes cúbicas, obtemos três pontos sobre uma circunferência, cada um separado por um ângulo de \( \dfrac{2\pi}{3} \), formando um triângulo equilátero no plano complexo.

## Exemplo 3

Vamos encontrar todas as soluções complexas da equação:

\[
z^3 = 1
\]

À primeira vista, parece óbvio que \( z = 1 \) é uma solução. Mas, como estamos trabalhando no plano complexo, sabemos que há três raízes cúbicas no total, igualmente espaçadas ao redor da circunferência unitária.

Como o argumento de um número complexo é definido a menos de múltiplos de \( 2\pi \), escrevemos 1 na forma exponencial como:

\[
1 = e^{i \cdot 2k\pi}, \quad k \in \mathbb{Z}
\]

Aplicando a fórmula geral das raízes com \( r = 1 \) e \( \theta = 0 \), obtemos:

\[
z_k = \sqrt[3]{1} \cdot e^{i\left(\frac{0 + 2k\pi}{3}\right)} = e^{i \cdot \frac{2k\pi}{3}}, \quad \text{para } k = 0, 1, 2
\]

Vamos agora calcular explicitamente as três raízes.

Para \( k = 0 \):

\[
z_0 = e^{i \cdot 0} = \cos(0) + i\sin(0) = 1
\]

Para \( k = 1 \):

\[
z_1 = e^{i \cdot \frac{2\pi}{3}} = \cos\left(\frac{2\pi}{3}\right) + i\sin\left(\frac{2\pi}{3}\right) = -\frac{1}{2} + \frac{\sqrt{3}}{2}i
\]

Para \( k = 2 \):

\[
z_2 = e^{i \cdot \frac{4\pi}{3}} = \cos\left(\frac{4\pi}{3}\right) + i\sin\left(\frac{4\pi}{3}\right) = -\frac{1}{2} - \frac{\sqrt{3}}{2}i
\]

Essas são as três raízes cúbicas de 1, dispostas no plano complexo como os vértices de um triângulo equilátero. Juntas, elas formam o que se conhece como as raízes cúbicas da unidade.
