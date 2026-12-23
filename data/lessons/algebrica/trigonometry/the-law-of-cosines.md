# A Lei dos Cossenos


## Definição

A lei dos cossenos relaciona os lados de qualquer triângulo por meio do ângulo oposto a um deles. Ela pode ser vista como uma generalização do teorema de Pitágoras, válida não apenas para triângulos retângulos, mas para todo triângulo: o quadrado de um lado é igual à soma dos quadrados dos outros dois lados, menos um termo corretivo que leva em conta o quão aberto é o ângulo entre eles. Para um triângulo com lados \(a, b, c\) e ângulo \(\theta\) oposto ao lado \(c\), a lei afirma:

\[
c^2 = a^2 + b^2 - 2ab \cos(\theta)
\]

Quando \(\theta = 90^\circ\), o termo do cosseno se anula e a fórmula se reduz exatamente ao teorema de Pitágoras, o que confirma que a lei dos cossenos é uma generalização estrita desse resultado. Para qualquer outro ângulo, o termo corretivo subtrai ou soma à soma \(a^2 + b^2\), dependendo de \(\theta\) ser agudo ou obtuso.

![Law of cosines triangle](svg/law-of-cosines.svg)

Para deduzir a fórmula, traça-se a altura \(h\) do vértice oposto a \(c\) até o lado \(b\). Isso divide \(b\) em dois segmentos: \(m = a\cos(\theta)\) e \(n = b - a\cos(\theta)\), enquanto a própria altura satisfaz \(h = a\sin(\theta)\). Aplicando o teorema de Pitágoras ao triângulo retângulo formado por \(n\), \(h\) e \(c\), obtém-se:

\[
\begin{align}
c^2 &= n^2 + h^2 \\\\[6pt]
&= (b - a\cos(\theta))^2 + (a\sin(\theta))^2 \\\\[6pt]
&= b^2 - 2ab\cos(\theta) + a^2\cos^2(\theta) + a^2\sin^2(\theta) \\\\[6pt]
&= b^2 - 2ab\cos(\theta) + a^2(\cos^2(\theta) + \sin^2(\theta))
\end{align}
\]

Como a identidade fundamental dá \(\sin^2(\theta) + \cos^2(\theta) = 1\), a expressão se simplifica para:

\[
c^2 = a^2 + b^2 - 2ab\cos(\theta)
\]

> A lei dos cossenos é frequentemente usada em conjunto com a lei dos senos, que oferece uma abordagem complementar para resolver triângulos quando diferentes combinações de lados e ângulos são conhecidas.

## Exemplo 1

Considere um triângulo com lados \(a = 8\), \(b = 6\) e ângulo compreendido \(\theta = 60^\circ\). O objetivo é determinar o comprimento do terceiro lado \(c\). Substituindo os valores conhecidos na lei dos cossenos, obtém-se:

\[
\begin{align}
c^2 &= a^2 + b^2 - 2ab\cos(\theta) \\\\[6pt]
&= 64 + 36 - 2(8)(6)\cos(60^\circ) \\\\[6pt]
&= 64 + 36 - 96 \cdot \frac{1}{2} \\\\[6pt]
&= 100 - 48 \\\\[6pt]
&= 52
\end{align}
\]

Tomando a raiz quadrada positiva, obtém-se \(c = \sqrt{52} = 2\sqrt{13} \approx 7,21\).

O comprimento do terceiro lado é aproximadamente 7,21 unidades.

## Exemplo 2

Considere um triângulo com lados \(a = 5\), \(b = 7\) e \(c = 9\). O objetivo é determinar o ângulo \(\theta\) oposto ao lado \(c\). Resolvendo a lei dos cossenos para \(\cos(\theta)\), obtém-se:

\[
\cos(\theta) = \frac{a^2 + b^2 - c^2}{2ab}
\]

Substituindo os valores conhecidos:

\[
\begin{align}
\cos(\theta) &= \frac{25 + 49 - 81}{2(5)(7)} \\\\[6pt]
&= \frac{-7}{70} \\\\[6pt]
&= -0,1
\end{align}
\]

Como \(\cos(\theta) < 0\), o ângulo \(\theta\) é obtuso. Tomando o arco-cosseno, obtém-se:

\[
\theta = \arccos(-0,1) \approx 95,7^\circ
\]

O ângulo oposto ao lado mais longo é aproximadamente \(95,7^\circ\).


## Interpretação vetorial

A lei dos cossenos admite uma leitura em termos de vetores que expõe sua estrutura mais profunda e a conecta ao produto interno. Considere um triângulo com vértice \(O\), e sejam \(\vec{u}\) e \(\vec{v}\) os dois lados de comprimentos \(a\) e \(b\) que partem de \(O\), de modo que \(a = \|\vec{u}\|\) e \(b = \|\vec{v}\|\). O terceiro lado do triângulo, de comprimento \(c\), é então representado pelo vetor \(\vec{v} - \vec{u}\), que une as extremidades de \(\vec{u}\) e \(\vec{v}\). Expandindo a norma ao quadrado desse vetor por meio da bilinearidade do produto interno, obtém-se:

\[
\begin{align}
\|\vec{v} - \vec{u}\|^2 &= (\vec{v} - \vec{u}) \cdot (\vec{v} - \vec{u}) \\\\[6pt]
&= \|\vec{v}\|^2 - 2\\,\vec{u} \cdot \vec{v} + \|\vec{u}\|^2
\end{align}
\]

A definição geométrica do produto interno afirma que:

\[\vec{u} \cdot \vec{v} = \|\vec{u}\|\|\vec{v}\|\cos\theta\]

\(\theta\) é o ângulo entre os dois vetores em \(O\), que coincide com o ângulo entre os lados \(a\) e \(b\) do triângulo. Substituindo essa identidade na expansão acima, obtém-se:

\[
c^2 = a^2 + b^2 - 2ab\cos\theta
\]

Desse ponto de vista, a lei dos cossenos é uma reformulação da identidade que define o produto interno em termos de comprimentos e ângulos. O termo corretivo \(-2ab\cos\theta\) que distingue um triângulo genérico de um retângulo nada mais é do que \(-2\\,\vec{u} \cdot \vec{v}\), e o caso pitagórico corresponde à situação em que os dois vetores são ortogonais, de modo que \(\vec{u} \cdot \vec{v} = 0\).
