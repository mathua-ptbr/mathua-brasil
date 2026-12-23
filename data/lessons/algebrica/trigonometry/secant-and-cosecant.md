# Secante e Cossecante


## Secante

Considere o círculo trigonométrico centrado na origem \(\text{O} = (0,0)\) com raio 1. Seja \(\theta\) um ângulo em posição padrão, e denote por \(\text{P}\) o ponto do círculo onde o lado terminal de \(\theta\) o intersecta. Trace a reta tangente ao círculo no ponto \(\text{P}\), e seja \(\text{S}\) o ponto onde essa reta tangente encontra o eixo \(x\). A secante do ângulo \(\theta\) é definida como o comprimento com sinal do segmento \(\overline{OS}\), isto é, a abscissa \(x_S\) do ponto \(\text{S}\):

\[
\sec(\theta) = \overline{OS} = x_S
\]

Para expressar esse comprimento em termos de grandezas trigonométricas conhecidas, considere o triângulo retângulo formado por \(\text{O}\), \(\text{P}\) e o pé da perpendicular de \(\text{P}\) ao eixo \(x\). Como \(\text{OP} = 1\) e a componente horizontal de \(\text{P}\) é \(\cos(\theta)\), enquanto a tangente em \(\text{P}\) é perpendicular ao raio \(\overline{OP}\), pode-se estabelecer por semelhança de triângulos que:

\[
\sec(\theta) = \frac{1}{\cos(\theta)}
\]

Como a secante é o inverso (recíproco) do cosseno, ela está definida apenas nos ângulos em que o cosseno não se anula. O cosseno é igual a zero em todos os múltiplos ímpares de \(\pi/2\), de modo que o domínio da secante exclui precisamente esses valores:

\[
\sec(\theta) = \frac{1}{\cos(\theta)}
\qquad \forall\\, \theta \neq \frac{\pi}{2} + k\pi, \quad k \in \mathbb{Z}
\]

A partir da construção geométrica, a secante mede o fator pelo qual o raio unitário deve ser prolongado para alcançar o ponto \(\text{S}\) onde a reta tangente em \(\text{P}\) encontra o eixo \(x\). Essa interpretação torna evidente por que \(|\sec(\theta)| \geq 1\) em todos os pontos onde a função está definida: o ponto de interseção \(\text{S}\) está necessariamente a uma distância da origem não menor que o próprio raio do círculo trigonométrico.

![Gráficos da secante e da cossecante](svg/sec-csc-cot-graphs.svg)

> Esta seção examina a secante do ponto de vista geométrico. Para as propriedades analíticas da função, incluindo domínio, simetria, limites, derivadas e integrais, consulte o verbete dedicado à função secante.

## Valores notáveis da secante

A seguir estão alguns valores comumente conhecidos de \(\sec(\theta)\) para ângulos selecionados, úteis em diversas aplicações da trigonometria:

\[
\begin{align}
\theta &= 0^\circ = 0\\,\text{rad}      && \sec(\theta) = 1 \\\\[6pt]
\theta &= 30^\circ = \pi/6\\,\text{rad} && \sec(\theta) = \tfrac{2\sqrt{3}}{3} \\\\[6pt]
\theta &= 45^\circ = \pi/4\\,\text{rad} && \sec(\theta) = \sqrt{2} \\\\[6pt]
\theta &= 60^\circ = \pi/3\\,\text{rad} && \sec(\theta) = 2 \\\\[6pt]
\theta &= 90^\circ = \pi/2\\,\text{rad} && \sec(\theta) \text{ é indefinida}
\end{align}
\]

## Identidades trigonométricas para a secante

+ \[ \text{1. } \quad \sec x = \frac{1}{\cos x} \]

+ \[ \text{2. } \quad 1 + \tan^{2} x = \sec^{2} x \]

+ \[ \text{3. } \quad \sec(-x) = \sec x \]

+ \[ \text{4. } \quad \sec x \\,\tan x = \frac{\sin x}{\cos^{2} x} \]

+ \[ \text{5. } \quad \sec^{2} x - \tan^{2} x = 1 \]

> Essas fórmulas reúnem as identidades mais úteis envolvendo a secante, incluindo a definição como inverso (recíproco), a identidade fundamental, a relação de simetria e transformações algébricas comuns. Para uma visão mais ampla, consulte a coleção completa de identidades trigonométricas.

## Cossecante

Considere novamente a mesma construção: a reta tangente traçada em \(\text{P}\) ao círculo trigonométrico encontra o eixo \(y\) em um ponto \(\text{Q}\). A cossecante do ângulo \(\theta\) é definida como o comprimento com sinal do segmento \(\overline{OQ}\), isto é, a ordenada \(y_Q\) do ponto \(\text{Q}\):

\[
\csc(\theta) = \overline{OQ} = y_Q
\]

Por um argumento análogo ao apresentado para a secante, aplicando semelhança de triângulos à configuração, obtém-se a seguinte expressão em termos do seno:

\[
\csc(\theta) = \frac{1}{\sin(\theta)}
\]

Como a cossecante é o inverso (recíproco) do seno, ela está definida apenas nos ângulos em que o seno não se anula. O seno é igual a zero em todos os múltiplos inteiros de \(\pi\), de modo que o domínio da cossecante exclui precisamente esses valores:

\[
\csc(\theta) = \frac{1}{\sin(\theta)} \qquad \forall\\, \theta \neq k\pi, \quad k \in \mathbb{Z}
\]

De modo análogo à secante, a cossecante mede o fator pelo qual o raio unitário deve ser prolongado para alcançar o ponto \(\text{Q}\) onde a reta tangente em \(\text{P}\) encontra o eixo \(y\). Essa interpretação torna evidente por que \(|\csc(\theta)| \geq 1\) em todos os pontos onde a função está definida: o ponto de interseção \(\text{Q}\) está necessariamente a uma distância da origem não menor que o próprio raio do círculo trigonométrico.

> Esta seção examina a cossecante do ponto de vista geométrico. Para as propriedades analíticas da função, incluindo domínio, simetria, limites, derivadas e integrais, consulte o verbete dedicado à função cossecante.

## Interpretação geométrica

Ambas as definições decorrem de um único objeto geométrico: a reta tangente traçada em \(\text{P}\) determina simultaneamente o ponto \(\text{S}\) no eixo \(x\) e o ponto \(\text{Q}\) no eixo \(y\), produzindo a secante e a cossecante a partir de uma só construção.

Isso também torna transparente o comportamento assimétrico das duas funções. Quando o lado terminal de \(\theta\) se aproxima de uma posição horizontal, a reta tangente em \(\text{P}\) fica quase paralela ao eixo \(x\), levando \(\text{S}\) ao infinito e tornando a secante ilimitada, enquanto \(\text{Q}\) permanece bem definido. A situação se inverte quando o lado terminal se aproxima de uma posição vertical.

## Valores notáveis da cossecante

A seguir estão alguns valores comumente conhecidos de \(\csc(\theta)\) para ângulos selecionados, úteis em diversas aplicações da trigonometria:

\[
\begin{align}
\theta &= 0^\circ = 0\\,\text{rad}      && \csc(\theta) \text{ é indefinida} \\\\[6pt]
\theta &= 30^\circ = \pi/6\\,\text{rad} && \csc(\theta) = 2 \\\\[6pt]
\theta &= 45^\circ = \pi/4\\,\text{rad} && \csc(\theta) = \sqrt{2} \\\\[6pt]
\theta &= 60^\circ = \pi/3\\,\text{rad} && \csc(\theta) = \tfrac{2\sqrt{3}}{3} \\\\[6pt]
\theta &= 90^\circ = \pi/2\\,\text{rad} && \csc(\theta) = 1
\end{align}
\]

## Funções secante e cossecante

A função secante \(f(x) = \sec(x)\) associa a cada ângulo \(x\), medido em radianos, o valor \(1/\cos(x)\). Seu gráfico é uma curva periódica de período \(2\pi\) e apresenta assíntotas verticais nos pontos em que o cosseno se anula, isto é, em \(x = \pi/2 + k\pi\) para \(k \in \mathbb{Z}\). O domínio de \(\sec(x)\) é formado por todos os números reais exceto esses pontos, enquanto sua imagem é \((-\infty, -1] \cup [1, +\infty)\).

+ Domínio: \( \{ x \in \mathbb{R} : \cos(x) \neq 0 \} = \{ x \in \mathbb{R} : x \neq \pi/2 + k\pi \text{ para todo } k \in \mathbb{Z} \} \)
+ Imagem: \( y \in (-\infty, -1] \cup [1, \infty) \)
+ Periodicidade: periódica em \( x \) com período \( 2\pi \)
+ Paridade: par, \( \sec(-x) = \sec(x) \)


A função cossecante \(f(x) = \csc(x)\) associa a cada ângulo \(x\), medido em radianos, o valor \(1/\sin(x)\). Seu gráfico é uma curva periódica de período \(2\pi\) e apresenta assíntotas verticais nos pontos em que o seno se anula, isto é, em \(x = k\pi\) para \(k \in \mathbb{Z}\). O domínio de \(\csc(x)\) é formado por todos os números reais exceto esses pontos, enquanto sua imagem é \((-\infty, -1] \cup [1, +\infty)\).

+ Domínio: \( \{ x \in \mathbb{R} : \sin(x) \neq 0 \} = \{ x \in \mathbb{R} : x \neq k\pi \text{ para todo } k \in \mathbb{Z} \} \)
+ Imagem: \( y \in (-\infty, -1] \cup [1, \infty) \)
+ Periodicidade: periódica em \( x \) com período \( 2\pi \)
+ Paridade: ímpar, \( \csc(-x) = -\csc(x) \)

## Identidades trigonométricas para a cossecante

+ \[ \text{1. } \quad \csc x = \frac{1}{\sin x} \]

+ \[ \text{2. } \quad 1 + \cot^{2} x = \csc^{2} x \]

+ \[ \text{3. } \quad \csc(-x) = -\\,\csc x \]

+ \[ \text{4. } \quad \csc x \\,\cot x = \frac{\cos x}{\sin^{2} x} \]

+ \[ \text{5. } \quad \csc^{2} x - \cot^{2} x = 1 \]

> Essas fórmulas reúnem as identidades mais úteis envolvendo a cossecante, incluindo a definição como inverso (recíproco), a identidade fundamental, a relação de simetria e transformações algébricas comuns. Para uma visão mais ampla, consulte a coleção completa de identidades trigonométricas.
