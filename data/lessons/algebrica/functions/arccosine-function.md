## Introdução

O verbete arco-seno e arco-cosseno define o arco-cosseno como o ângulo cujo cosseno é um valor dado. Aqui o arco-cosseno é uma função real de variável real.

O cosseno é periódico, então assume cada valor de $[-1, 1]$ infinitas vezes e não tem inversa em todo o $\mathbb{R}.$ Restrito ao intervalo $[0, \pi],$ ele é contínuo e estritamente decrescente, e aplica esse intervalo sobre $[-1, 1].$ O cosseno restrito é uma bijeção, e sua função inversa é o arco-cosseno:

$$\arccos : [-1, 1] \to [0, \pi]$$

A função $f(x) = \arccos(x)$ associa a cada $x \in [-1, 1]$ o único ângulo em $[0, \pi],$ medido em radianos, cujo cosseno é igual a $x.$ Seu gráfico é a reflexão do ramo restrito do cosseno em relação à reta $y = x.$

![IMG. 1](/diagrams/algebrica/arccosine-function-1.svg)

As duas composições coincidem com a função identidade em conjuntos diferentes. Aplicar o cosseno após o arco-cosseno devolve $x$ para todo $x \in [-1, 1],$ enquanto aplicar o arco-cosseno após o cosseno devolve $\theta$ apenas quando $\theta$ está no intervalo restrito:

$$
\begin{align}
\cos(\arccos(x)) &= x \quad \forall x \in [-1, 1] \\[6pt]
\arccos(\cos(\theta)) &= \theta \quad \iff \quad \theta \in [0, \pi]
\end{align}
$$

> Fora desse intervalo o arco-cosseno devolve o ângulo em $[0, \pi]$ que tem o mesmo cosseno que $\theta.$ Para $\theta = -\frac{\pi}{3}$ o cosseno é igual a $\frac{1}{2},$ então $\arccos(\cos(-\pi/3)) = \frac{\pi}{3}.$

## Propriedades

Como inversa do cosseno restrito, o arco-cosseno tem as seguintes propriedades.

+ Domínio: $x \in [-1, 1]$
+ Imagem: $0 \leq y \leq \pi$
+ Periodicidade: o arco-cosseno não é periódico.
+ Paridade: nem par nem ímpar, com $\arccos(-x) = \pi - \arccos(x)$
+ Monotonicidade: estritamente decrescente em todo o domínio
+ Raiz: $x = 1,$ o único ponto do domínio em que a função se anula
+ Pontos de máximo e mínimo: o valor máximo $\pi$ é atingido em $x = -1$ e o valor mínimo 0 em $x = 1.$

O arco-cosseno é limitado, e seu mínimo e seu máximo são atingidos nos extremos do domínio. A relação $\arccos(-x) = \pi - \arccos(x)$ torna o gráfico simétrico em relação ao ponto $\left(0, \frac{\pi}{2}\right).$ Para todo $x \in [-1, 1],$ o arco-cosseno e o arco-seno satisfazem a identidade:

$$\arcsin(x) + \arccos(x) = \frac{\pi}{2}$$

Como o seno é não negativo em $[0, \pi],$ a identidade fundamental fornece expressões algébricas para o seno e a tangente do ângulo $\arccos(x):$

$$
\begin{align}
\sin(\arccos(x)) &= \sqrt{1 - x^2} \\[6pt]
\tan(\arccos(x)) &= \frac{\sqrt{1 - x^2}}{x}
\end{align}
$$

A primeira identidade vale para todo $x \in [-1, 1],$ enquanto a segunda vale para $x \in [-1, 1]$ com $x \neq 0,$ pois $\tan(\arccos(0)) = \tan\left(\frac{\pi}{2}\right)$ não está definida.

O arco-cosseno também tem uma representação em termos do logaritmo complexo. Para $x \in [-1, 1],$ faça $w = \arccos(x)$ e $u = e^{iw}.$ A fórmula de Euler transforma $\cos(w) = x$ na equação do 2º grau $u^2 - 2xu + 1 = 0.$ Como $\sin(w) \geq 0,$ a raiz correspondente é $u = x + i\sqrt{1 - x^2} = e^{i\arccos(x)}.$ Tomando o valor principal do logaritmo complexo, obtemos:

$$\arccos(x) = -i\mathrm{Log}\left(x + i\sqrt{1 - x^2}\right)$$

Aqui $\mathrm{Log}$ é o valor principal do logaritmo complexo, definido por $\mathrm{Log}(z) = \ln|z| + i\mathrm{Arg}(z),$ em que $\mathrm{Arg}(z) \in (-\pi, \pi].$ Para $w \in [0, \pi],$ o argumento principal de $e^{iw}$ é $w,$ inclusive em $w = \pi.$ Assim a fórmula também vale para $x = -1,$ em que $\mathrm{Log}(-1) = i\pi.$

## Limites, derivadas e integrais da função arco-cosseno

O arco-cosseno é contínuo em $[-1, 1]$ porque é a inversa da restrição contínua e estritamente monótona do cosseno. Para determinar seu comportamento perto da origem, faça $y = \frac{\pi}{2} - \arccos(x).$ Então $y \to 0$ quando $x \to 0,$ e $x = \sin(y).$ O quociente abaixo é, portanto, igual a $-y/\sin(y),$ então o limite fundamental $\sin(y)/y \to 1$ fornece:

$$\lim_{x \to 0} \frac{\arccos(x) - \frac{\pi}{2}}{x} = -1$$

Assim a reta $y = \frac{\pi}{2} - x$ é a aproximação de primeira ordem do gráfico do arco-cosseno perto da origem.

A função é diferenciável no intervalo aberto $(-1, 1).$ Sua derivada decorre da regra da derivada da função inversa. Para $x \in (-1, 1),$ faça $y = \arccos(x).$ Então $y \in (0, \pi)$ e $\cos(y) = x.$ Derivando essa identidade em relação a $x,$ obtemos $-\sin(y)y' = 1.$ Como o seno é positivo nesse intervalo, $\sin(y) = \sqrt{1 - \cos^2(y)} = \sqrt{1 - x^2},$ e a derivada é:

$$\frac{d}{dx}\arccos(x) = -\frac{1}{\sqrt{1 - x^2}}$$

A derivada é uma função algébrica, embora o arco-cosseno não seja. Ela é o oposto da derivada do arco-seno, como exige a identidade $\arcsin(x) + \arccos(x) = \frac{\pi}{2}.$ Quando $x$ se aproxima de qualquer um dos extremos por dentro do domínio, a derivada tende a $-\infty:$

$$\lim_{x \to 1^-} -\frac{1}{\sqrt{1 - x^2}} = -\infty \qquad \lim_{x \to -1^+} -\frac{1}{\sqrt{1 - x^2}} = -\infty$$

O gráfico tem, portanto, tangentes verticais laterais nos pontos $(1, 0)$ e $(-1, \pi).$ O cosseno tem tangentes horizontais em $x = 0$ e $x = \pi,$ e a reflexão em relação à reta $y = x$ as transforma em tangentes verticais.

![IMG. 2](/diagrams/algebrica/arcsine-and-arccosine-4.svg)

A integral indefinida é calculada por partes, derivando o arco-cosseno e integrando o fator constante $1:$

$$\int \arccos(x) \ dx = x\arccos(x) + \int \frac{x}{\sqrt{1 - x^2}} \ dx$$

Como o numerador é igual a $-\dfrac{1}{2}$ vezes a derivada de $1 - x^2,$ a substituição $u = 1 - x^2$ reduz a integral restante à integral de uma potência. A primitiva é:

$$\int \arccos(x) \ dx = x\arccos(x) - \sqrt{1 - x^2} + c$$

O arco-cosseno não é ímpar, mas sua simetria de ponto determina a integral definida em todo o domínio. Os valores em $x$ e $-x$ têm soma $\pi$ e média $\dfrac{\pi}{2},$ então a área é igual à do retângulo de base 2 e altura $\dfrac{\pi}{2}.$ Na metade positiva do domínio, calculando a primitiva, obtemos o valor $1:$

$$\int_{-1}^{1} \arccos(x) \ dx = \pi \qquad \int_0^1 \arccos(x) \ dx = 1$$

## Monotonicidade e convexidade

A derivada $-\dfrac{1}{\sqrt{1 - x^2}}$ é negativa em todos os pontos de $(-1, 1),$ então o arco-cosseno é estritamente decrescente em todo o seu domínio e não tem pontos estacionários. Seu máximo é $\pi$ e seu mínimo é 0. Ambos são atingidos nos extremos, em que a função é contínua mas não diferenciável.

A convexidade e a concavidade são determinadas pela segunda derivada:

$$\frac{d^2}{dx^2}\arccos(x) = -\frac{x}{\left(1 - x^2\right)^{3/2}}$$

O denominador é positivo em $(-1, 1),$ então a segunda derivada tem o sinal de $-x.$ O gráfico é convexo em $(-1, 0)$ e côncavo em $(0, 1).$ O ponto $\left(0, \frac{\pi}{2}\right)$ é um ponto de inflexão porque a segunda derivada se anula em $x = 0$ e troca de sinal nesse ponto. A reta tangente ao gráfico nesse ponto é a reta $y = \frac{\pi}{2} - x.$

## Série de Maclaurin

A série de Maclaurin do arco-cosseno é obtida a partir de sua derivada. Para $|t| < 1,$ a derivada tem a expansão binomial:

$$-\frac{1}{\sqrt{1 - t^2}} = -\sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}t^{2n}$$

Aqui $\binom{2n}{n}$ é o coeficiente binomial central de ordem $n.$

Uma série de potências pode ser integrada termo a termo dentro de seu intervalo de convergência. Integrando de 0 a $x$ e usando $\arccos(0) = \dfrac{\pi}{2},$ obtemos a seguinte série de potências, cujo raio de convergência é $1:$

$$\arccos(x) = \frac{\pi}{2} - \sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}\frac{x^{2n+1}}{2n+1} = \frac{\pi}{2} - x - \frac{x^3}{6} - \frac{3x^5}{40} - \frac{5x^7}{112} - \cdots$$

Além do termo constante, aparecem apenas potências ímpares, porque $\arccos(x) - \dfrac{\pi}{2}$ é ímpar. Todos os coeficientes após a constante são negativos, em concordância com o decrescimento estrito da função. Retendo os dois primeiros termos, obtemos a aproximação $\arccos(x) \approx \dfrac{\pi}{2} - x$ para $x$ pequeno.

Em $x = 1$ o termo geral é assintótico a $\dfrac{1}{2\sqrt{\pi}n^{3/2}},$ então a série converge absolutamente. O teorema de Abel permite tomar o limite quando $x \to 1^-$ na identidade da série de potências. Como $\arccos(1) = 0,$ a série positiva subtraída do termo constante tem soma $\dfrac{\pi}{2}:$

$$\sum_{n=0}^{\infty} \frac{1}{4^n}\binom{2n}{n}\frac{1}{2n+1} = \frac{\pi}{2}$$

A estimativa assintótica também mostra que a série converge lentamente em $x = 1.$ Quando $|x|$ é bem menor que 1, as potências de $x$ decaem rapidamente, e poucos termos fornecem um valor preciso de $\arccos(x).$
