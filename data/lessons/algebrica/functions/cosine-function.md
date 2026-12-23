## Introdução

A construção geométrica do cosseno a partir do círculo trigonométrico é desenvolvida em seno e cosseno. Aqui o cosseno é tratado como uma função real de uma variável real.

A função cosseno $f(x) = \cos(x)$ associa a cada ângulo $x,$ medido em radianos, o seu valor de cosseno correspondente. Seu gráfico é uma onda periódica com período $2\pi$ e amplitude 1, oscilando entre $-1$ e 1. A função tem todos os números reais em seu domínio, e sua imagem é o intervalo $[-1, 1].$ Em $[0, \pi],$ o cosseno é estritamente decrescente de 1 a $-1,$ e a inversa dessa restrição é a função arco-cosseno.

![IMG. 1](/diagrams/algebrica/sine-and-cosine-4.svg)

Junto com a função seno, o cosseno modela fenômenos periódicos. No movimento harmônico simples, o deslocamento de uma massa em uma mola ou de um pêndulo é um cosseno do tempo, e a aceleração, como sua segunda derivada, é novamente um cosseno com sinal oposto.

## Propriedades

As propriedades a seguir da função cosseno decorrem de sua definição no círculo trigonométrico.

+ Domínio: $x \in \mathbb{R}$
+ Imagem: $-1 \leq y \leq 1$
+ Periodicidade: periódica em $x$ com período $2\pi$
+ Paridade: par, com $\cos(-x) = \cos(x)$
+ Monotonicidade: decrescente onde $\sin(x) > 0$ e crescente onde $\sin(x) < 0,$ em intervalos alternados de comprimento $\pi.$
+ Raízes: $x = \dfrac{\pi}{2} + n\pi$ com $n \in \mathbb{Z}$
+ Nenhuma das raízes é um número inteiro, pois $\dfrac{\pi}{2} + n\pi$ é irracional para todo $n \in \mathbb{Z}.$
+ Pontos de máximo e mínimo: o valor máximo 1 é atingido em $x = 2k\pi$ e o valor mínimo $-1$ em $x = \pi + 2k\pi,$ com $k \in \mathbb{Z}.$

## Limites, derivadas e integrais da função cosseno

Um limite notável da função cosseno é:

$$\lim_{x \to 0} \frac{1 - \cos(x)}{x} = 0$$

Próximo da origem, a diferença $1 - \cos(x)$ tende a zero mais rapidamente que $x,$ de modo que a razão tende a zero.

A função $\cos(x)$ é contínua e diferenciável para todo valor real de $x.$ Sua derivada é:

$$\frac{d}{dx}\cos(x) = -\sin(x)$$

Derivando repetidamente, a função retorna a si mesma após quatro passos:

$$
\begin{align}
\frac{d^2}{dx^2}\cos(x) &= -\cos(x) \\[6pt]
\frac{d^3}{dx^3}\cos(x) &= \sin(x) \\[6pt]
\frac{d^4}{dx^4}\cos(x) &= \cos(x)
\end{align}
$$

As derivadas se repetem com período quatro, de modo que a $n$-ésima derivada tem a forma fechada:

$$\frac{d^n}{dx^n}\cos(x) = \cos\left(x + \frac{n\pi}{2}\right)$$

Como a derivada de $\sin(x)$ é $\cos(x),$ a integral indefinida da função cosseno é:

$$\int \cos(x) \ dx = \sin(x) + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função cosseno também pode ser escrita usando números imaginários. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\cos(x) = \frac{e^{ix} + e^{-ix}}{2}$$

## Série de Maclaurin

A série de Maclaurin de uma função é sua série de Taylor centrada na origem, uma série de potências cujas somas parciais aproximam a função perto de $x = 0.$ Para a função cosseno, a série converge para todo número real:

$$\cos(x) = \sum_{n=0}^{\infty} \frac{(-1)^n x^{2n}}{(2n)!} = 1 - \frac{x^2}{2!} + \frac{x^4}{4!} - \frac{x^6}{6!} + \cdots$$

Apenas potências pares aparecem, em concordância com o fato de o cosseno ser uma função par. Mantendo os dois primeiros termos, obtém-se a aproximação $\cos(x) \approx 1 - \dfrac{x^2}{2}$ para $x$ pequeno. A diferença $1 - \cos(x)$ fica então próxima de $\dfrac{x^2}{2},$ o que recupera o limite $\dfrac{1 - \cos(x)}{x} \to 0$ quando $x \to 0.$
