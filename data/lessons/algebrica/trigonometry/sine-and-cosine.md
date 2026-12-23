# Seno e cosseno


## Introdução

Seno e cosseno são as duas funções trigonométricas principais. Dado um ângulo orientado \( \theta \), representado no círculo trigonométrico por um ponto \( P \), o seno e o cosseno de \( \theta \) são definidos, respectivamente, como a coordenada \( y \) e a coordenada \( x \) de \( P \). O círculo trigonométrico é o círculo de raio 1 centrado na origem, descrito pela equação:

\[
x^2+y^2=1
\]

Um ângulo orientado é positivo quando descrito por uma rotação no sentido anti-horário e negativo quando descrito por uma rotação no sentido horário. Todos os ângulos que diferem por um múltiplo inteiro de \( 2\pi \) identificam o mesmo ponto no círculo trigonométrico e, portanto, são representados como \( \theta+2k\pi \) com \( k \in \mathbb{Z} \).

## Definição de seno e cosseno

Considere um ângulo orientado \( \theta \) e o ponto \( P \) no círculo trigonométrico associado a \( \theta \). O seno de \( \theta \) é definido como a coordenada \( y \) de \( P \). Ele coincide com a razão entre o cateto \( \overline{OQ} \) e a hipotenusa \( \overline{OP} \) do triângulo retângulo inscrito no círculo trigonométrico e, como \( \overline{OP} = 1 \), obtém-se:

\[
\sin(\theta) = \frac{\overline{OQ}}{\overline{OP}} = \frac{\overline{OQ}}{1} = y_P
\]

De modo análogo, o cosseno de \( \theta \) é definido como a coordenada \( x \) de \( P \).

![Círculo trigonométrico com as projeções de seno e cosseno](svg/unit-circle-sine-cosine.svg) Ele coincide com a razão entre o cateto \( \overline{OR} \) e a hipotenusa \( \overline{OP} \), de modo que:

\[
\cos(\theta) = \frac{\overline{OR}}{\overline{OP}} = \frac{\overline{OR}}{1} = x_P
\]

> O seno e o cosseno de um ângulo nada mais são do que as projeções do ponto \( P \) sobre os eixos coordenados: o seno sobre o eixo \( y \) e o cosseno sobre o eixo \( x \).

## Identidade fundamental da trigonometria

Os valores de seno e cosseno satisfazem uma propriedade conhecida como identidade fundamental da trigonometria:
\[ \sin^2\theta + \cos^2\theta = 1 \]
Geometricamente, essa identidade representa o teorema de Pitágoras aplicado ao triângulo \( OPR \) inscrito no círculo trigonométrico, em que \( PR \) e \( \overline{OR} \) correspondem aos catetos, e \( \overline{OP} \) é a hipotenusa de comprimento unitário.

## Identidades trigonométricas

+ \[
\text{1. } \quad \sin(2x) = 2\\,\sin(x)\cos(x)
\]

+ \[
\text{2. } \quad \cos(2x) = \cos^{2}(x) - \sin^{2}(x)
\]

+ \[
\text{3. } \quad \cos(2x) = 1 - 2\sin^{2}(x)
\]

+ \[
\text{4. } \quad \cos(2x) = 2\cos^{2}(x) - 1
\]

+ \[
\text{5. } \quad \sin(x+y) = \sin(x)\cos(y) + \cos(x)\sin(y)
\]

+ \[
\text{6. } \quad \cos(x+y) = \cos(x)\cos(y) - \sin(x)\sin(y)
\]

> Essas identidades capturam as relações mais essenciais entre seno e cosseno. Elas decorrem diretamente da geometria do círculo trigonométrico e formam a base de muitas transformações trigonométricas. Para uma visão mais ampla, consulte a coleção completa de identidades trigonométricas.

## Periodicidade

Seno e cosseno assumem valores entre \(-1\) e 1, pois os comprimentos dos segmentos \( \overline{OR} \) e \( \overline{PR} \) não podem exceder o raio, que é igual a 1.

Se um múltiplo inteiro de uma volta completa for adicionado a um ângulo \( \theta \), os valores de seno e cosseno permanecem inalterados, pois o ponto \( P \) retorna à mesma posição no círculo trigonométrico. Dessa propriedade segue que seno e cosseno são funções periódicas de período \( 2 \pi \):
\[ \sin\theta = \sin(\theta + 2 \pi k) \quad k \in \mathbb{Z} \]
\[ \cos\theta = \cos(\theta + 2 \pi k) \quad k \in \mathbb{Z} \]
Isso significa que as funções repetem seus valores a cada \( 2 \pi \), refletindo a natureza cíclica do movimento circular.

## Tangente e cotangente

A razão entre o seno e o cosseno de um ângulo \(\theta \) é igual à tangente desse ângulo:

\[
\\tan(\\theta) = \\frac{\\sin(\\theta)}{\\cos(\\theta)}
\]

A razão entre o cosseno e o seno de um ângulo \(\theta \) é igual à cotangente desse ângulo:

\[
\cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)}
\]

## Valores notáveis

As tabelas a seguir reúnem os valores do seno nos ângulos mais frequentemente encontrados, expressos em radianos.

\[
\begin{align}
x &= -\pi/2  &\quad& \sin(-\pi/2) = -1 \\\\[6pt]
x &= -\pi/3  &\quad& \sin(-\pi/3) = -\sqrt{3}/2 \\\\[6pt]
x &= -\pi/4  &\quad& \sin(-\pi/4) = -\sqrt{2}/2 \\\\[6pt]
x &= -\pi/6  &\quad& \sin(-\pi/6) = -1/2 \\\\[6pt]
x &= 0       &\quad& \sin(0) = 0 \\\\[6pt]
x &= \pi/6   &\quad& \sin(\pi/6) = 1/2 \\\\[6pt]
x &= \pi/4   &\quad& \sin(\pi/4) = \sqrt{2}/2 \\\\[6pt]
x &= \pi/3   &\quad& \sin(\pi/3) = \sqrt{3}/2 \\\\[6pt]
x &= \pi/2   &\quad& \sin(\pi/2) = 1
\end{align}
\]


As tabelas a seguir reúnem os valores do cosseno nos ângulos mais frequentemente encontrados, expressos em radianos.

\[
\begin{align}
x &= -\pi/2  &\quad& \cos(-\pi/2) = 0 \\\\[6pt]
x &= -\pi/3  &\quad& \cos(-\pi/3) = 1/2 \\\\[6pt]
x &= -\pi/4  &\quad& \cos(-\pi/4) = \sqrt{2}/2 \\\\[6pt]
x &= -\pi/6  &\quad& \cos(-\pi/6) = \sqrt{3}/2 \\\\[6pt]
x &= 0       &\quad& \cos(0) = 1 \\\\[6pt]
x &= \pi/6   &\quad& \cos(\pi/6) = \sqrt{3}/2 \\\\[6pt]
x &= \pi/4   &\quad& \cos(\pi/4) = \sqrt{2}/2 \\\\[6pt]
x &= \pi/3   &\quad& \cos(\pi/3) = 1/2 \\\\[6pt]
x &= \pi/2   &\quad& \cos(\pi/2) = 0
\end{align}
\]

## Função seno e função cosseno

![Gráficos do seno e do cosseno](svg/sine-cosine-graph.svg)

A função seno \(f(x) = \sin(x) \) associa a cada ângulo \(x\), expresso em radianos, o seu valor de seno correspondente. Seu gráfico é uma onda periódica de período \(2 \pi \) e amplitude 1, oscilando entre -1 e 1. A função \( f(x) = \sin x \) tem todos os números reais em seu domínio, mas sua imagem é \( -1 \leq \sin(x) \leq 1 \).

+ Domínio: \(x \in \mathbb{R} \)
+ Imagem: \(y \in \mathbb{R} : -1 \leq y \leq\ 1 \)
+ Periodicidade: periódica em \(x\) com período \( 2 \pi \)
+ Paridade: ímpar, \( \sin(-x) = -\sin(x)\)

A função cosseno \( f(x) = \cos(x) \) associa a cada ângulo \( x \), expresso em radianos, o seu valor de cosseno correspondente. Seu gráfico é uma onda periódica de período \( 2 \pi \) e amplitude 1, oscilando entre -1 e 1. A função \( f(x) = \cos x \) tem todos os números reais em seu domínio, mas sua imagem é \( -1 \leq \cos(x) \leq 1 \).

+ Domínio: \( x \in \mathbb{R} \)
+ Imagem: \( y \in \mathbb{R} : -1 \leq y \leq 1 \)
+ Periodicidade: periódica em \( x \) com período \( 2\pi \)
+ Paridade: par, \( \cos(-x) = \cos(x) \)

## Seno e cosseno no contexto hiperbólico

No caso circular, o seno e o cosseno de um ângulo \( \theta \) são obtidos a partir do círculo trigonométrico de raio 1, em que o ponto sobre a circunferência fornece as coordenadas \( (\cos\theta,\\, \sin\theta) \). Uma construção intimamente relacionada existe no contexto hiperbólico, em que a curva de referência é a hipérbole equilátera

\[
x^{2} - y^{2} = 1
\]

Aqui, em vez de um ângulo determinado por um setor circular, considera-se um setor hiperbólico cuja área identifica um parâmetro \(x\). O ponto da hipérbole associado a essa área tem coordenadas:

\[
\cosh(x) = \frac{e^{x} + e^{-x}}{2}
\]
\[
\sinh(x) = \frac{e^{x} - e^{-x}}{2}
\]

Essas expressões espelham as definições circulares, mas surgem de um arcabouço geométrico diferente. Assim como \( \cos\theta \) e \( \sin\theta \) descrevem como um ponto se move ao redor do círculo trigonométrico, o seno e o cosseno hiperbólicos ( \( \sinh(x), \\, \cosh(x) \) ) descrevem como um ponto evolui ao longo da hipérbole à medida que o setor hiperbólico cresce.

## Estrutura trigonométrica dos números complexos

Seno e cosseno também são os blocos de construção da forma trigonométrica de um número complexo. Qualquer número complexo \( z = a + bi \) pode ser escrito como:

\[z = r(\cos\theta + i\sin\theta)\]

em que \( r = \sqrt{a^2 + b^2} \) é o módulo e \( \theta = \arctan(b/a) \) é o argumento. Nessa representação, seno e cosseno não descrevem mais um ponto sobre um círculo, mas a direção e o módulo de um número complexo no plano.

## Aplicações em integração

As identidades e propriedades do seno e do cosseno não se limitam à trigonometria. Elas se tornam ferramentas essenciais em integrais, particularmente na técnica conhecida como substituição trigonométrica, em que expressões da forma:

\[\sqrt{a^2 - x^2}\]
\[\sqrt{x^2 + a^2}\]
\[\sqrt{x^2 - a^2}\]

são simplificadas substituindo a variável \( x \) por uma função trigonométrica adequada. A abordagem funciona justamente porque as identidades pitagóricas do seno e do cosseno transformam a expressão sob a raiz quadrada em um quadrado perfeito, eliminando completamente o radical.

## Ortogonalidade do seno e do cosseno

Além de seu significado geométrico no círculo trigonométrico, seno e cosseno possuem uma propriedade analítica mais profunda que emerge quando são considerados ao longo de um período completo. Quando integradas em um intervalo simétrico completo, funções trigonométricas com frequências diferentes comportam-se de maneira independente umas das outras. Esse fenômeno é conhecido como ortogonalidade. Mais precisamente, para quaisquer inteiros \( n \) e \( m \), valem as seguintes relações no intervalo \( [-\pi, \pi] \):

\[
\begin{aligned}
\int_{-\pi}^{\pi} \sin(nx)\cos(mx)\\,dx &= 0 \\\\[6pt]
\int_{-\pi}^{\pi} \cos(nx)\cos(mx)\\,dx &=
\begin{cases}
\pi & n = m \neq 0 \\\\
0 & n \ne m
\end{cases} \\\\[6pt]
\int_{-\pi}^{\pi} \sin(nx)\sin(mx)\\,dx &=
\begin{cases}
\pi & n = m \\\\
0 & n \ne m
\end{cases}
\end{aligned}
\]


Essas identidades expressam o fato de que ondas trigonométricas com frequências distintas não se sobrepõem quando calculadas por média via integração em \( [-\pi,\pi] \). Em outras palavras, a contribuição de uma frequência desaparece quando testada contra uma frequência diferente ao longo de um período completo. Essa situação é análoga à de vetores perpendiculares na geometria euclidiana. Lá, dois vetores são ortogonais se seu produto escalar é zero. Aqui, a integral:

\[
\langle f, g \rangle =
\int_{-\pi}^{\pi} f(x)g(x)\\,dx
\]

desempenha um papel análogo (atua como um produto interno). Quando essa integral se anula, as funções comportam-se como direções mutuamente perpendiculares em um espaço de funções.

> Essa propriedade revela que seno e cosseno formam um sistema de oscilações estruturalmente independente. Por causa dessa ortogonalidade, torna-se possível isolar componentes harmônicas individuais dentro de uma função periódica, uma ideia desenvolvida sistematicamente na teoria das Séries de Fourier.
