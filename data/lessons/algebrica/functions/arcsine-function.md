## Introdução

O verbete arco-seno e arco-cosseno define o arco-seno como o ângulo associado a um dado valor de seno. Aqui o arco-seno é uma função real de variável real.

O seno é periódico, então assume cada valor de $[-1, 1]$ infinitas vezes e não tem inversa em todo o $\mathbb{R}.$ Restrito ao intervalo $\left[-\frac{\pi}{2}, \frac{\pi}{2}\right],$ ele é contínuo e estritamente crescente, e aplica esse intervalo sobre $[-1, 1].$ O seno restrito é uma bijeção, e sua função inversa é o arco-seno:

$$\arcsin : [-1, 1] \to \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]$$

A função $f(x) = \arcsin(x)$ associa a cada $x \in [-1, 1]$ o único ângulo em $\left[-\frac{\pi}{2}, \frac{\pi}{2}\right],$ medido em radianos, cujo seno é igual a $x.$ Seu gráfico é a reflexão do ramo restrito do seno em relação à reta $y = x.$

![IMG. 1](/diagrams/algebrica/arcsine-function-1.svg)

As duas composições têm domínios diferentes nos quais retornam o argumento. Aplicar o seno após o arco-seno retorna todo $x \in [-1, 1],$ enquanto aplicar o arco-seno após o seno retorna $\theta$ apenas quando $\theta$ está no intervalo restrito:

$$
\begin{align}
\sin(\arcsin(x)) &= x \quad \forall x \in [-1, 1] \\[6pt]
\arcsin(\sin(\theta)) &= \theta \quad \iff \quad \theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]
\end{align}
$$

> Fora desse intervalo o arco-seno retorna o ângulo em $\left[-\frac{\pi}{2}, \frac{\pi}{2}\right]$ que tem o mesmo seno que $\theta.$ Para $\theta = \frac{3\pi}{4}$ o seno é igual a $\frac{\sqrt{2}}{2},$ então $\arcsin(\sin(3\pi/4)) = \frac{\pi}{4}.$

## Propriedades

Como inversa do seno restrito, o arco-seno tem as seguintes propriedades.

+ Domínio: $x \in [-1, 1]$
+ Imagem: $-\dfrac{\pi}{2} \leq y \leq \dfrac{\pi}{2}$
+ Periodicidade: o arco-seno não é periódico.
+ Paridade: ímpar, com $\arcsin(-x) = -\arcsin(x)$
+ Monotonicidade: estritamente crescente em todo o domínio
+ Raízes: $x = 0,$ o único ponto do domínio em que a função se anula
+ Pontos de máximo e mínimo: o valor máximo $\dfrac{\pi}{2}$ é atingido em $x = 1$ e o valor mínimo $-\dfrac{\pi}{2}$ em $x = -1.$

O arco-seno é limitado, e seu mínimo e seu máximo são atingidos nos extremos do domínio, e não em pontos estacionários interiores. Para todo $x \in [-1, 1],$ o arco-seno e o arco-cosseno satisfazem a identidade:

$$\arcsin(x) + \arccos(x) = \frac{\pi}{2}$$

Como o cosseno é não negativo em $\left[-\frac{\pi}{2}, \frac{\pi}{2}\right],$ a identidade fundamental expressa as funções trigonométricas do ângulo $\arcsin(x)$ na forma algébrica:

$$
\begin{align}
\cos(\arcsin(x)) &= \sqrt{1 - x^2} \\[6pt]
\tan(\arcsin(x)) &= \frac{x}{\sqrt{1 - x^2}}
\end{align}
$$

A primeira identidade vale para todo $x \in [-1, 1],$ enquanto a segunda vale para $x \in (-1, 1),$ onde o denominador não se anula.

O arco-seno também tem uma representação em termos do logaritmo complexo. Para $x \in [-1, 1],$ faça $w = \arcsin(x)$ e $u = e^{iw}.$ A fórmula de Euler transforma $\sin(w) = x$ na equação do 2º grau $u^2 - 2ixu - 1 = 0.$ Como $\cos(w) \geq 0,$ a raiz correspondente é $u = \sqrt{1 - x^2} + ix = e^{i\arcsin(x)}.$ Tomando o logaritmo complexo principal, obtém-se:

$$\arcsin(x) = -i\ln\left(ix + \sqrt{1 - x^2}\right)$$

Aqui $\ln$ denota o ramo principal.

## Limites, derivadas e integrais da função arco-seno

Perto da origem, tanto a curva do arco-seno quanto a do seno têm a reta $y = x$ como aproximação de primeira ordem. Para o arco-seno, faça $y = \arcsin(x).$ Então $x = \sin(y)$ e $y \to 0$ quando $x \to 0,$ de modo que o limite fundamental $\sin(y)/y \to 1$ fornece:

$$\lim_{x \to 0} \frac{\arcsin(x)}{x} = 1$$

A função é contínua em $[-1, 1]$ e derivável no intervalo aberto $(-1, 1).$ Sua derivada decorre da regra da derivada da função inversa. Para $x \in (-1, 1),$ faça $y = \arcsin(x).$ Então $y \in \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)$ e $\sin(y) = x.$ Derivando essa identidade em relação a $x,$ obtém-se $\cos(y)y' = 1.$ Como o cosseno é positivo nesse intervalo, $\cos(y) = \sqrt{1 - \sin^2(y)} = \sqrt{1 - x^2},$ e a derivada é:

$$\frac{d}{dx}\arcsin(x) = \frac{1}{\sqrt{1 - x^2}}$$

A derivada é uma função algébrica, embora o arco-seno não seja. Quando $x$ se aproxima de qualquer um dos extremos por dentro do domínio, a derivada tende a $+\infty:$

$$\lim_{x \to 1^-} \frac{1}{\sqrt{1 - x^2}} = +\infty \qquad \lim_{x \to -1^+} \frac{1}{\sqrt{1 - x^2}} = +\infty$$

O gráfico, portanto, atinge os pontos $\left(1, \frac{\pi}{2}\right)$ e $\left(-1, -\frac{\pi}{2}\right)$ com tangente vertical. O seno tem tangentes horizontais em $x = \pm\frac{\pi}{2},$ e a reflexão em relação à reta $y = x$ as transforma em verticais.

![IMG. 2](/diagrams/algebrica/arcsine-and-arccosine-3.svg)

A integral indefinida é calculada por partes, derivando o arco-seno e integrando o fator constante $1:$

$$\int \arcsin(x) \ dx = x\arcsin(x) - \int \frac{x}{\sqrt{1 - x^2}} \ dx$$

A integral restante é elementar. Como o numerador é igual a $-\dfrac{1}{2}$ vezes a derivada de $1 - x^2,$ a substituição $u = 1 - x^2$ a reduz à integral de uma potência. O resultado é:

$$\int \arcsin(x) \ dx = x\arcsin(x) + \sqrt{1 - x^2} + c$$

Em um intervalo simétrico a integral definida se anula, pois o arco-seno é ímpar. Na metade positiva do domínio a primitiva fornece:

$$\int_0^1 \arcsin(x) \ dx = \frac{\pi}{2} - 1$$

## Monotonicidade e convexidade

A derivada $\dfrac{1}{\sqrt{1 - x^2}}$ é positiva em todo ponto de $(-1, 1),$ então o arco-seno é estritamente crescente em todo o seu domínio e não tem pontos estacionários. Seu mínimo é $-\dfrac{\pi}{2}$ e seu máximo é $\dfrac{\pi}{2}.$ Ambos são atingidos nos extremos, onde a função é contínua mas não derivável.

A convexidade e a concavidade são determinadas pela segunda derivada:

$$\frac{d^2}{dx^2}\arcsin(x) = \frac{x}{\left(1 - x^2\right)^{3/2}}$$

O denominador é positivo em $(-1, 1),$ então a segunda derivada tem o sinal de $x.$ O gráfico é côncavo em $(-1, 0)$ e convexo em $(0, 1).$ A origem é um ponto de inflexão porque a segunda derivada se anula em $x = 0$ e muda de sinal nesse ponto. Sua tangente é a reta $y = x.$

## Série de Maclaurin

A série de Maclaurin do arco-seno é obtida a partir de sua derivada. Para $|t| < 1,$ a derivada tem a expansão binomial:

$$\frac{1}{\sqrt{1 - t^2}} = \sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}t^{2n}$$

Aqui $\binom{2n}{n}$ é o coeficiente binomial central de ordem $n.$

Uma série de potências pode ser integrada termo a termo dentro de seu intervalo de convergência. Integrando de 0 a $x$ e usando $\arcsin(0) = 0,$ obtém-se uma série de potências de raio $1:$

$$\arcsin(x) = \sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}\frac{x^{2n+1}}{2n+1} = x + \frac{x^3}{6} + \frac{3x^5}{40} + \frac{5x^7}{112} + \cdots$$

Aparecem apenas potências ímpares porque o arco-seno é ímpar. Os coeficientes são todos positivos, em contraste com os coeficientes alternados da série do seno. Retendo o primeiro termo, obtém-se a aproximação $\arcsin(x) \approx x$ para $x$ pequeno. Dividindo a série por $x$ e tomando $x \to 0,$ obtém-se $\dfrac{\arcsin(x)}{x} \to 1.$

Em $x = 1$ a série ainda converge, e sua soma é o valor da função nesse ponto:

$$\sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}\frac{1}{2n+1} = \frac{\pi}{2}$$

O termo geral se comporta como $\dfrac{1}{2\sqrt{\pi}n^{3/2}}$ quando $n$ cresce, então a série converge lentamente em $x = 1$ e é ineficiente para calcular $\pi.$ Quando $|x|$ é bem menor que 1, as potências de $x$ decaem rapidamente, e poucos termos fornecem um valor preciso de $\arcsin(x).$
