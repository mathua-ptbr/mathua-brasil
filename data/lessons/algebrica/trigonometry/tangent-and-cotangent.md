# Tangente e Cotangente


## Introdução

A tangente e a cotangente são duas razões trigonométricas derivadas do seno e do cosseno. Dado um ângulo orientado \(\theta\), a tangente é definida como a razão entre o seno de \(\theta\) e o seu cosseno, e a cotangente como a razão inversa:

\[
\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)} \qquad \cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)}
\]

Ambas admitem uma interpretação geométrica precisa no círculo trigonométrico, onde aparecem como comprimentos com sinal de segmentos associados ao lado terminal do ângulo. Diferentemente do seno e do cosseno, que estão definidos para todo número real, a tangente e a cotangente não estão definidas em toda parte: a tangente não está definida onde o cosseno se anula, e a cotangente onde o seno se anula.

![Tangente no círculo trigonométrico](svg/unit-circle-tangent.svg)

## Tangente

Considere o círculo trigonométrico de centro na origem \(\text{O} = (0,0)\) e raio 1. Seja \(\theta\) um ângulo em posição padrão, e denote por \(\text{P}\) o ponto do círculo em que o lado terminal de \(\theta\) o intersecta.

* O ponto \(\text{S} = (1, 0)\) é onde o círculo encontra a reta vertical \(x = 1\). A reta que passa por \(\text{S}\) e é perpendicular ao eixo \(x\) é tangente ao círculo trigonométrico em \(\text{S}\).
* Prolongue a semirreta que parte de \(\text{O}\) e passa por \(\text{P}\) até que ela encontre essa reta tangente vertical em um ponto \(\text{T}\).
* O comprimento com sinal do segmento \(\overline{ST}\) define a tangente de \(\theta\):

\[
\tan(\theta) = \overline{ST}
\]

Da definição, segue que a tangente trigonométrica é um valor numérico que representa uma razão, enquanto a tangente geométrica é uma reta. As duas não devem ser confundidas: a tangente trigonométrica quantifica a relação entre o seno e o cosseno de um ângulo, enquanto a tangente geométrica é a reta que toca um círculo em exatamente um ponto.

Os triângulos \(\text{OST}\) e \(\text{ORP}\) são semelhantes por construção. Sua proporcionalidade fornece:

\[
\frac{\overline{ST}}{\overline{OS}} = \frac{\overline{RP}}{\overline{OR}}
\]

Pela definição de seno e cosseno, tem-se \(\overline{RP} = \sin(\theta)\) e \(\overline{OR} = \cos(\theta)\), de modo que:

\[
\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)}
\]

Como o cosseno se anula em \(\theta = \dfrac{\pi}{2} + k\pi\) para todo \(k \in \mathbb{Z}\), a tangente não está definida nesses valores:

\[
\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)} \qquad \theta \neq \frac{\pi}{2} + k\pi \quad k \in \mathbb{Z}
\]

## Valores notáveis da tangente

A tabela a seguir reúne os valores de \( \tan(x) \) nos ângulos mais frequentemente encontrados, expressos em radianos.

\[
\begin{align}
x &= -\pi/3  &\quad& \tan(-\pi/3) = -\sqrt{3} \\\\[6pt]
x &= -\pi/4  &\quad& \tan(-\pi/4) = -1 \\\\[6pt]
x &= -\pi/6  &\quad& \tan(-\pi/6) = -1/\sqrt{3} \\\\[6pt]
x &= 0       &\quad& \tan(0) = 0 \\\\[6pt]
x &= \pi/6   &\quad& \tan(\pi/6) = 1/\sqrt{3} \\\\[6pt]
x &= \pi/4   &\quad& \tan(\pi/4) = 1 \\\\[6pt]
x &= \pi/3   &\quad& \tan(\pi/3) = \sqrt{3}
\end{align}
\]

## Identidades trigonométricas para a tangente

+ \[  \text{1.} \quad \tan(x+y) = \frac{\tan(x) + \tan(y)}{1 - \tan(x)\tan(y)} \]

+ \[ \text{2.} \quad  \tan(x-y) = \frac{\tan(x) - \tan(y)}{1 + \tan(x)\tan(y)} \]

+ \[\text{3.} \quad  \tan(2x) = \frac{2\\,\tan(x)}{1 - \tan^{2}(x)} \]

+ \[ \text{4.} \quad  \tan\left(\frac{x}{2}\right) = \frac{\sin x}{1 + \cos x} = \frac{1 - \cos x}{\sin x} \]

+ \[\text{5.} \quad  1 + \tan^{2}(x) = \sec^{2}(x)\]
+ \[\text{6.} \quad  \tan(x)\\,\cot(x) = 1\]

> Essas identidades descrevem como a tangente se comporta sob adição, subtração, duplicação, metade e relações recíprocas de ângulos. Elas complementam as identidades para o seno e o cosseno e são especialmente úteis ao simplificar expressões ou transformar equações trigonométricas. Para uma visão mais ampla, consulte a coleção completa de identidades trigonométricas.

## Cotangente

O inverso da tangente é chamado de cotangente e é denotado por \(\cot(\theta).\) Geometricamente, corresponde ao comprimento com sinal de um segmento \(\overline{ZV}\) construído sobre a reta tangente horizontal no topo do círculo trigonométrico, de modo análogo à construção para a tangente. Pode ser expressa como:

\[
\cot(\theta) = \frac{1}{\tan(\theta)} = \frac{\cos(\theta)}{\sin(\theta)} = \overline{ZV}
\]

Como o seno se anula em \(\theta = k\pi\) para todo \(k \in \mathbb{Z}\), a cotangente não está definida nesses valores:

\[
\cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)} \qquad \theta \neq k\pi \quad k \in \mathbb{Z}
\]

## Identidades trigonométricas para a cotangente

+ \[\text{1.} \quad  \cot(x+y) = \frac{\cot(x)\cot(y) - 1}{\cot(x) + \cot(y)}\]

+ \[\text{2.} \quad  \cot(x-y) = \frac{\cot(x)\cot(y) + 1}{\cot(y) - \cot(x)}\]

+ \[\text{3.} \quad  \cot(2x) = \frac{\cot^{2}(x) - 1}{2\\,\cot(x)}  \]

+ \[\text{4.} \quad \cot\left(\frac{x}{2}\right) = \frac{1 + \cos x}{\sin x}\]
+ \[\text{5.} \quad 1 + \cot^{2}(x) = \csc^{2}(x)\]

> Essas identidades descrevem como a cotangente se comporta sob adição, subtração, duplicação, metade e relações recíprocas de ângulos.

## Funções tangente e cotangente

A função tangente \(f(x) = \tan(x)\) associa a cada ângulo \(x\), expresso em radianos, o seu valor correspondente de tangente. Seu gráfico é uma curva periódica de período \(\pi\), que cruza o eixo horizontal em todo múltiplo inteiro de \(\pi\) e apresenta assíntotas verticais em \(x = \pi/2 + k\pi\) para \(k \in \mathbb{Z}\), onde o cosseno se anula. O domínio de \(\tan(x)\) é formado por todos os números reais, exceto esses valores, e sua imagem é toda a reta real.

* Domínio: \( \left\\{ x \in \mathbb{R} : x \neq \frac{\pi}{2} + k\pi \text{ para todo } k \in \mathbb{Z} \right\\} \)
* Imagem: \( y \in \mathbb{R} \)
* Periodicidade: periódica em \( x \) com período \( \pi \)
* Paridade: ímpar, \( \tan(-x) = -\tan(x) \)


A função cotangente \( f(x) = \cot(x) \) associa a cada ângulo \( x \), expresso em radianos, o seu valor correspondente de cotangente. Seu gráfico é uma curva periódica de período \( \pi \), com assíntotas verticais em \( x = k\pi \) para \( k \in \mathbb{Z} \), onde o seno se anula. O domínio exclui esses pontos, e a imagem é toda a reta real.

* Domínio: \( \left\\{ x \in \mathbb{R} : x \neq k\pi \text{ para todo } k \in \mathbb{Z} \right\\} \)
* Imagem: \( y \in \mathbb{R} \)
* Periodicidade: periódica em \( x \) com período \( \pi \)
* Paridade: ímpar, \( \cot(-x) = -\cot(x) \)
## Tangente e cotangente no contexto complexo

Na teoria dos números complexos, a tangente e a cotangente surgem da forma trigonométrica de um número complexo. Qualquer número complexo \(z = a + bi\) pode ser escrito como:

\[
z = r(\cos\theta + i\sin\theta)
\]

onde \(r = \sqrt{a^2+b^2}\) é o módulo e \(\theta\) é o argumento. Nessa representação, a tangente do argumento satisfaz:

\[
\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)} = \frac{b/r}{a/r} = \frac{b}{a}
\]

de modo que a tangente do argumento de um número complexo coincide com a razão entre sua parte imaginária e sua parte real. Essa é a base da fórmula \(\theta = \arctan(b/a)\), usada para recuperar o argumento a partir das componentes cartesianas de \(z\).

Uma conexão mais profunda surge por meio da forma exponencial. Pela fórmula de Euler:

\[
e^{i\theta} = \cos\theta + i\sin\theta
\]

pode-se expressar a tangente inteiramente em termos de exponenciais complexas:

\[
\tan(\theta) = \frac{\sin\theta}{\cos\theta} = \frac{e^{i\theta} - e^{-i\theta}}{i(e^{i\theta} + e^{-i\theta})}
\]

Essa expressão espelha a estrutura da tangente hiperbólica, que é definida como \(\tanh(x) = (e^x - e^{-x})/(e^x + e^{-x})\), e revela que as duas estão relacionadas pela substituição \(x \to i\theta\):

\[
\tan(\theta) = -i\tanh(i\theta)
\]

Essa identidade reflete a unidade mais profunda entre a trigonometria circular e a hiperbólica, ambas emergindo do mesmo arcabouço exponencial sobre os números complexos.

## A substituição de Weierstrass

A fórmula do arco metade para a tangente é o ponto de partida de uma das técnicas mais úteis do cálculo integral, a substituição de Weierstrass. A substituição é definida por:

\[
t = \tan\\!\left(\frac{x}{2}\right)
\]

A partir dessa atribuição, derivam-se as expressões racionais do seno e do cosseno em termos de \(t\):

\[
\begin{align}
\sin x &= \frac{2t}{1+t^{2}} \\\\[6pt]
\cos x &= \frac{1-t^{2}}{1+t^{2}}
\end{align}
\]

O diferencial se transforma de acordo:

\[
dx = \frac{2\\,dt}{1+t^{2}}
\]

Qualquer integral cujo integrando seja uma função racional de \(\sin x\) e \(\cos x\) torna-se uma integral de uma função racional na única variável \(t\), que pode ser calculada por decomposição em frações parciais. A identidade do arco metade conecta, assim, a integração trigonométrica com a integração de funções racionais.
