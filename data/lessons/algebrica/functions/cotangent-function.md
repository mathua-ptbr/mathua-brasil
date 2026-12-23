## Introdução

> A construção geométrica da cotangente a partir do círculo trigonométrico é desenvolvida em tangente e cotangente. Aqui, a cotangente é tratada como uma função real de variável real.

A função cotangente $f(x) = \cot(x)$ associa a cada ângulo $x,$ medido em radianos, seu valor correspondente de cotangente. Seu gráfico é uma curva periódica de período $\pi$ e tem assíntotas verticais onde o seno de $x$ se anula, em $x = k\pi$ com $k \in \mathbb{Z}.$ O domínio é o conjunto de todos os números reais exceto esses pontos, e a imagem é todo o $\mathbb{R}.$

![IMG. 1](/diagrams/algebrica/tangent-and-cotangent-5.svg)


A cotangente é a razão entre cosseno e seno, então ela diverge onde o seno se aproxima de zero e cruza o eixo horizontal onde o cosseno se anula:

$$\cot(x) = \frac{\cos(x)}{\sin(x)}$$

No intervalo $(0, \pi)$ a curva desce de $+\infty$ perto de $x = 0$ até $-\infty$ perto de $x = \pi,$ cruzando o zero em $x = \pi/2.$

## Propriedades

As propriedades a seguir da função cotangente decorrem de sua definição como a razão entre cosseno e seno.

+ Domínio: $\{\ x \in \mathbb{R} \mid x \neq k\pi \ \text{ para todo } k \in \mathbb{Z} \ \}$
+ Imagem: $y \in \mathbb{R}$
+ Periodicidade: periódica em $x$ com período $\pi$
+ Paridade: ímpar, com $\cot(-x) = -\cot(x)$
+ Monotonicidade: decrescente em cada intervalo $\left(k\pi, \pi + k\pi\right)$ com $k \in \mathbb{Z}$
+ Raízes: $x = \frac{\pi}{2} + n\pi$ com $n \in \mathbb{Z}$
+ Nenhuma raiz é um número inteiro, pois $\frac{\pi}{2} + n\pi$ é irracional para todo $n \in \mathbb{Z}.$

## Limites, derivadas e integrais da função cotangente

Um limite notável descreve a cotangente em uma vizinhança da origem:

$$\lim_{x \to 0} x\cot(x) = 1$$

O comportamento perto da assíntota na origem é descrito por limites laterais. Quando $x$ se aproxima de 0 pela direita, o seno é positivo e tende a zero enquanto o cosseno tende a 1, então a função cresce sem limite,

$$\lim_{x \to 0^+} \cot(x) = +\infty$$

enquanto pela esquerda o seno é negativo e os valores divergem para menos infinito,

$$\lim_{x \to 0^-} \cot(x) = -\infty$$

A função é contínua e diferenciável em seu domínio. Sua derivada é:

$$\frac{d}{dx}\cot(x) = -\csc^2(x)$$

A integral indefinida é:

$$\int \cot(x) \ dx = \ln|\sin(x)| + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função cotangente também pode ser escrita usando números imaginários. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\cot(x) = \frac{i\left(e^{ix} + e^{-ix}\right)}{e^{ix} - e^{-ix}}$$

## Função inversa

Em todo o seu domínio a cotangente não é injetora, porque o período $\pi$ faz com que ela repita cada valor em cada ramo. Restrita ao intervalo aberto $\left(0, \pi\right),$ onde é contínua e estritamente decrescente, a cotangente é uma bijeção sobre $\mathbb{R}$ e admite uma função inversa, a arco-cotangente:

$$\mathrm{arccot} : \mathbb{R} \to \left(0, \pi\right)$$

Nesse domínio restrito $\mathrm{arccot}(\cot(x)) = x,$ e $\cot(\mathrm{arccot}(y)) = y$ para todo $y$ real.
