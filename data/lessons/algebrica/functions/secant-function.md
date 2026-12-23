## Introdução

> A construção geométrica da secante a partir do círculo trigonométrico é desenvolvida em secante e cossecante. Aqui, a secante é tratada como uma função real de variável real.

A função secante $f(x) = \sec(x)$ associa a cada ângulo $x,$ medido em radianos, o inverso do seu valor de cosseno, definida onde $\cos(x) \neq 0.$ Seu gráfico é uma curva periódica de período $2\pi$ e possui assíntotas verticais onde o cosseno de $x$ se anula, em $x = \pi/2 + k\pi$ com $k \in \mathbb{Z}.$ O domínio é o conjunto de todos os números reais exceto esses pontos, e a imagem é $(-\infty, -1] \cup [1, +\infty).$

![IMG. 1](/diagrams/algebrica/secant-and-cosecant-3.svg)


A secante é o inverso do cosseno, então ela permanece limitada onde o cosseno está próximo de $\pm 1$ e cresce sem limite à medida que o cosseno se aproxima de zero:

$$\sec(x) = \frac{1}{\cos(x)}$$

Como o cosseno nunca excede 1 em valor absoluto, seu inverso nunca fica entre $-1$ e 1, e cada ramo atinge um único extremo de 1 ou $-1$ onde o cosseno é igual a $\pm 1$ antes de divergir em direção às assíntotas vizinhas.

## Propriedades

As propriedades a seguir da função secante decorrem de sua definição como o inverso do cosseno.

+ Domínio: $\{\ x \in \mathbb{R} \mid x \neq \frac{\pi}{2} + k\pi \ \text{ para todo } k \in \mathbb{Z} \ \}$
+ Imagem: $y \in (-\infty, -1] \cup [1, +\infty)$
+ Periodicidade: periódica em $x$ com período $2\pi$
+ Paridade: par, com $\sec(-x) = \sec(x)$
+ O gráfico possui assíntotas verticais em $x = \frac{\pi}{2} + k\pi$ com $k \in \mathbb{Z}$

## Relação com a tangente

A secante e a tangente estão ligadas por uma identidade fundamental. Dividindo $\sin^2(x) + \cos^2(x) = 1$ por $\cos^2(x)$ e usando as definições de inverso, obtemos:

$$\sec^2(x) = 1 + \tan^2(x)$$

As duas funções compartilham as mesmas assíntotas verticais, e a secante cresce junto com a tangente.

## Limites, derivadas e integrais da função secante

Próximo da origem o cosseno atinge seu máximo, então a secante assume seu menor valor positivo:

$$\lim_{x \to 0} \sec(x) = 1$$

O comportamento próximo da primeira assíntota vertical é descrito por limites laterais. À medida que $x$ se aproxima de $\pi/2$ pela esquerda, o cosseno é positivo e tende a zero, então a função cresce sem limite,

$$\lim_{x \to \frac{\pi}{2}^-} \sec(x) = +\infty$$

enquanto pela direita o cosseno é negativo e os valores divergem para menos infinito,

$$\lim_{x \to \frac{\pi}{2}^+} \sec(x) = -\infty$$

A função é contínua e diferenciável em seu domínio. Sua derivada é:

$$\frac{d}{dx}\sec(x) = \sec(x)\tan(x)$$

A integral indefinida é:

$$\int \sec(x) \ dx = \ln\left|\sec(x) + \tan(x)\right| + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função secante também pode ser escrita usando números complexos. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\sec(x) = \frac{2}{e^{ix} + e^{-ix}}$$
