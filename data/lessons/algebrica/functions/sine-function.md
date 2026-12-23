## Introdução

A construção geométrica do seno a partir do círculo trigonométrico é desenvolvida em seno e cosseno. Aqui o seno é tratado como uma função real de variável real.

A função seno $f(x) = \sin(x)$ associa a cada ângulo $x,$ medido em radianos, o seu valor de seno correspondente. Seu gráfico é uma onda periódica de período $2\pi$ e amplitude 1, oscilando entre $-1$ e 1. A função tem todos os números reais em seu domínio, e sua imagem é o intervalo $[-1, 1].$

![IMG. 1](/diagrams/algebrica/sine-and-cosine-3.svg)

Junto com a função cosseno, o seno modela fenômenos periódicos. No movimento harmônico simples, o deslocamento de uma massa presa a uma mola ou de um pêndulo varia senoidalmente com o tempo, e a velocidade, como sua derivada, também é senoidal.

## Propriedades

As propriedades a seguir da função seno decorrem de sua definição no círculo trigonométrico.

+ Domínio: $x \in \mathbb{R}$
+ Imagem: $-1 \leq y \leq 1$
+ Periodicidade: periódica em $x$ com período $2\pi$
+ Paridade: ímpar, com $\sin(-x) = -\sin(x)$
+ Monotonicidade: crescente onde $\cos(x) > 0$ e decrescente onde $\cos(x) < 0,$ em intervalos alternados de comprimento $\pi.$
+ Raízes: $x = n\pi$ com $n \in \mathbb{Z}$
+ O único valor inteiro entre as raízes é $x = 0,$ pois $n\pi$ é irracional para todo $n \neq 0.$
+ Pontos de máximo e mínimo: o valor máximo 1 é atingido em $x = \dfrac{\pi}{2} + 2k\pi$ e o valor mínimo $-1$ em $x = \dfrac{3\pi}{2} + 2k\pi,$ com $k \in \mathbb{Z}.$

## Limites, derivadas e integrais da função seno

Um limite notável envolvendo a função seno descreve seu comportamento em uma vizinhança da origem e é usado para calcular sua derivada. Quando $x$ se aproxima de zero, $\sin(x)$ torna-se cada vez mais próximo de $x$ quando ambos são medidos em radianos, de modo que perto da origem a curva do seno é quase indistinguível da reta $y = x.$ Isso é expresso por:

$$\lim_{x \to 0} \frac{\sin(x)}{x} = 1$$

A função $\sin(x)$ é contínua e diferenciável para todo valor real de $x.$ Sua derivada é:

$$\frac{d}{dx}\sin(x) = \cos(x)$$

Derivando novamente, cada derivada sucessiva decorre da anterior, e após quatro passos a função retorna a si mesma:

$$
\begin{align}
\frac{d^2}{dx^2}\sin(x) &= -\sin(x) \\[6pt]
\frac{d^3}{dx^3}\sin(x) &= -\cos(x) \\[6pt]
\frac{d^4}{dx^4}\sin(x) &= \sin(x)
\end{align}
$$

As derivadas se repetem com período quatro, de modo que a $n$-ésima derivada tem a forma fechada:

$$\frac{d^n}{dx^n}\sin(x) = \sin\left(x + \frac{n\pi}{2}\right)$$

Como a derivada de $-\cos(x)$ é $\sin(x),$ a integral indefinida da função seno é:

$$\int \sin(x) \ dx = -\cos(x) + c$$

> Um tratamento mais amplo das integrais trigonométricas, com as técnicas de transformação e substituição para os casos mais complexos, é apresentado em integrais de funções trigonométricas.

A função seno também pode ser escrita usando números imaginários. Com $e^{ix}$ a função exponencial de base $e$ e $i$ a unidade imaginária, a fórmula de Euler fornece:

$$\sin(x) = \frac{e^{ix} - e^{-ix}}{2i}$$

## Monotonicidade e convexidade

A função seno é crescente onde a derivada $\cos(x)$ é positiva e decrescente onde ela é negativa. Dentro de cada período, os intervalos de crescimento e decrescimento são:

$$
\begin{align}
\text{crescimento:} \quad & \left(-\frac{\pi}{2} + 2k\pi, \frac{\pi}{2} + 2k\pi\right) \\[6pt]
\text{decrescimento:} \quad & \left(\frac{\pi}{2} + 2k\pi, \frac{3\pi}{2} + 2k\pi\right)
\end{align}
$$

Em ambos os casos $k \in \mathbb{Z},$ e os extremos desses intervalos são os pontos de máximo e mínimo.

A segunda derivada determina a convexidade e a concavidade. Ela é:

$$\frac{d^2}{dx^2}\sin(x) = -\sin(x)$$

O gráfico é côncavo onde $\sin(x) > 0$ e convexo onde $\sin(x) < 0.$ Os dois comportamentos se encontram nos pontos de inflexão $x = n\pi$ com $n \in \mathbb{Z},$ onde a segunda derivada se anula e muda de sinal. Estes coincidem com as raízes da função.

## Série de Maclaurin

A série de Maclaurin de uma função é sua série de Taylor centrada na origem, uma série de potências cujas somas parciais aproximam a função perto de $x = 0$ e são usadas para calcular seus valores e para calcular limites e integrais. Para a função seno, a série converge para todo número real:

$$\sin(x) = \sum_{n=0}^{\infty} \frac{(-1)^n x^{2n+1}}{(2n+1)!} = x - \frac{x^3}{3!} + \frac{x^5}{5!} - \frac{x^7}{7!} + \cdots$$

Apenas potências ímpares aparecem, em concordância com o fato de o seno ser uma função ímpar. Mantendo o primeiro termo, obtém-se a aproximação $\sin(x) \approx x$ para $x$ pequeno, o que recupera o limite $\dfrac{\sin(x)}{x} \to 1$ quando $x \to 0.$
