## Introdução

> A construção geométrica da tangente a partir do círculo trigonométrico é desenvolvida em tangente e cotangente. Aqui, a tangente é tratada como uma função real de variável real.

A função tangente $f(x) = \tan(x)$ associa a cada ângulo $x,$ medido em radianos, o seu valor de tangente correspondente. Seu gráfico é uma curva periódica de período $\pi$ e possui assíntotas verticais onde o cosseno de $x$ se anula, em $x = \pi/2 + k\pi$ com $k \in \mathbb{Z}.$ O domínio é o conjunto de todos os números reais exceto esses pontos, e a imagem é todo o $\mathbb{R}.$

![IMG. 1](/diagrams/algebrica/tangent-and-cotangent-4.svg)


A tangente é a razão entre seno e cosseno, então varia lentamente onde ambos variam suavemente e cresce ou decresce sem limite à medida que o cosseno se aproxima de zero:

$$\tan(x) = \frac{\sin(x)}{\cos(x)}$$

 Próximo da origem a curva é quase uma reta, com $\tan(x)$ próximo de $x$ para $x$ pequeno, e ela se torna mais inclinada à medida que $x$ se aproxima da primeira descontinuidade.

## Propriedades

As propriedades a seguir da função tangente decorrem de sua definição como razão entre seno e cosseno.

+ Domínio: $\{\ x \in \mathbb{R} \mid x \neq \frac{\pi}{2} + k\pi \ \text{ para todo } k \in \mathbb{Z} \ \}$
+ Imagem: $y \in \mathbb{R}$
+ Periodicidade: periódica em $x$ com período $\pi$
+ Paridade: ímpar, com $\tan(-x) = -\tan(x)$
+ Monotonicidade: crescente em cada intervalo $\left(-\frac{\pi}{2} + k\pi, \frac{\pi}{2} + k\pi\right)$ com $k \in \mathbb{Z}$
+ Raízes: $x = n\pi$ com $n \in \mathbb{Z}$
+ O único valor inteiro entre as raízes é $x = 0,$ pois $n\pi$ é irracional para todo $n \neq 0.$

## Limites, derivadas e integrais da função tangente

Um limite notável descreve a tangente em uma vizinhança da origem:

$$\lim_{x \to 0} \frac{\tan(x)}{x} = 1$$

O comportamento próximo da primeira assíntota vertical é descrito por limites laterais. À medida que $x$ se aproxima de $\pi/2$ pela esquerda, o cosseno é positivo e tende a zero, então a função cresce sem limite,

$$\lim_{x \to \frac{\pi}{2}^-} \tan(x) = +\infty$$

enquanto pela direita o cosseno é negativo e os valores divergem para menos infinito,

$$\lim_{x \to \frac{\pi}{2}^+} \tan(x) = -\infty$$

A função é contínua e diferenciável em seu domínio. Sua derivada é:

$$\frac{d}{dx}\tan(x) = \sec^2(x)$$

A integral indefinida é:

$$\int \tan(x) \ dx = -\ln|\cos(x)| + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função tangente também pode ser escrita usando números imaginários. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\tan(x) = \frac{e^{ix} - e^{-ix}}{i\left(e^{ix} + e^{-ix}\right)}$$

## Função inversa

Em todo o seu domínio a tangente não é injetora, pois o período $\pi$ faz com que ela repita cada valor em cada ramo. Restrita ao intervalo aberto $\left(-\frac{\pi}{2}, \frac{\pi}{2}\right),$ onde é contínua e estritamente crescente, a tangente é uma bijeção sobre $\mathbb{R}$ e admite uma função inversa, a função arco-tangente:

$$\arctan : \mathbb{R} \to \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)$$

Nesse domínio restrito $\arctan(\tan(x)) = x,$ e $\tan(\arctan(y)) = y$ para todo $y$ real.
