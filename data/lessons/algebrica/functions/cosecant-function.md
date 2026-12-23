## Introdução

> A construção geométrica da cossecante a partir do círculo trigonométrico é desenvolvida em secante e cossecante. Aqui, a cossecante é tratada como uma função real de variável real.

A função cossecante $f(x) = \csc(x)$ associa a cada ângulo $x,$ medido em radianos, o inverso do seu valor de seno, definida onde $\sin(x) \neq 0.$ Seu gráfico é uma curva periódica de período $2\pi$ e tem assíntotas verticais onde o seno de $x$ se anula, em $x = k\pi$ com $k \in \mathbb{Z}.$ O domínio é o conjunto de todos os números reais exceto esses pontos, e a imagem é $(-\infty, -1] \cup [1, +\infty).$

![IMG. 1](/diagrams/algebrica/secant-and-cosecant-4.svg)


A cossecante é o inverso do seno, então ela permanece limitada onde o seno está próximo de $\pm 1$ e cresce sem limite à medida que o seno se aproxima de zero:

$$\csc(x) = \frac{1}{\sin(x)}$$

Como o seno nunca ultrapassa 1 em valor absoluto, seu inverso nunca fica entre $-1$ e 1, e cada ramo atinge um único extremo de 1 ou $-1$ onde o seno é igual a $\pm 1$ antes de divergir em direção às assíntotas vizinhas.

## Propriedades

As propriedades a seguir da função cossecante decorrem de sua definição como o inverso do seno.

+ Domínio: $\{\ x \in \mathbb{R} \mid x \neq k\pi \ \text{ para todo } k \in \mathbb{Z} \ \}$
+ Imagem: $y \in (-\infty, -1] \cup [1, +\infty)$
+ Periodicidade: periódica em $x$ com período $2\pi$
+ Paridade: ímpar, com $\csc(-x) = -\csc(x)$
+ O gráfico tem assíntotas verticais em $x = k\pi$ com $k \in \mathbb{Z}$

## Relação com a cotangente

A cossecante e a cotangente estão ligadas por uma identidade fundamental. Dividindo $\sin^2(x) + \cos^2(x) = 1$ por $\sin^2(x)$ e usando as definições de inverso, obtemos:

$$\csc^2(x) = 1 + \cot^2(x)$$

As duas funções compartilham as mesmas assíntotas verticais, e a cossecante cresce junto com a cotangente.

## Limites, derivadas e integrais da função cossecante

Perto de $x = \pi/2$ o seno atinge seu máximo, então a cossecante assume seu menor valor positivo:

$$\lim_{x \to \frac{\pi}{2}} \csc(x) = 1$$

O comportamento perto da assíntota vertical na origem é descrito por limites laterais. À medida que $x$ se aproxima de 0 pela direita, o seno é positivo e tende a zero, então a função cresce sem limite,

$$\lim_{x \to 0^+} \csc(x) = +\infty$$

enquanto pela esquerda o seno é negativo e os valores divergem para menos infinito,

$$\lim_{x \to 0^-} \csc(x) = -\infty$$

A função é contínua e diferenciável em seu domínio. Sua derivada é:

$$\frac{d}{dx}\csc(x) = -\csc(x)\cot(x)$$

A integral indefinida é:

$$\int \csc(x) \ dx = -\ln\left|\csc(x) + \cot(x)\right| + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função cossecante também pode ser escrita usando números imaginários. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\csc(x) = \frac{2i}{e^{ix} - e^{-ix}}$$
