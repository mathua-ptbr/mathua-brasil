# Teorema Fundamental do Cálculo


## Introdução

O Teorema Fundamental do Cálculo estabelece a relação exata entre diferenciação e integração. Essas duas operações surgem de motivações iniciais diferentes. A diferenciação descreve a variação instantânea, enquanto a integração mede a quantidade acumulada. O teorema prova que, sob hipóteses adequadas de regularidade, elas são processos inversos. O resultado é tradicionalmente dividido em duas afirmações complementares:

+ O Primeiro Teorema Fundamental do Cálculo
+ O Segundo Teorema Fundamental do Cálculo

> Como será mostrado nas seções seguintes, o Primeiro Teorema Fundamental garante que toda função contínua em um intervalo fechado admite uma primitiva, construída explicitamente via integração. O Segundo expressa a consequência prática: a integral definida de uma função em um intervalo pode ser calculada diretamente a partir de qualquer uma de suas primitivas, avaliada nos extremos.

## O Primeiro Teorema Fundamental do Cálculo

Seja \( f \) contínua em um intervalo fechado \( [a,b] \). Defina a função:

\[
F(x) = \int_a^x f(t)\\,dt
\]

para \( x \in [a,b] \). Então \( F \) é contínua em \( [a,b] \), diferenciável em \( (a,b) \), e:

\[
F'(x) = f(x)
\]

Essa afirmação garante que a função definida pelo acúmulo de área desde um limite inferior fixo até um limite superior variável é diferenciável, e sua derivada coincide com o integrando original. Para justificar esse resultado, considere o quociente de diferenças:

\[
\frac{F(x+h) - F(x)}{h}
= \frac{1}{h} \left( \int_a^{x+h} f(t)\\,dt - \int_a^x f(t)\\,dt \right)
\]

As integrais definidas satisfazem a propriedade de aditividade sobre intervalos adjacentes:

\[
\int_a^b f(t)\\,dt + \int_b^c f(t)\\,dt = \int_a^c f(t)\\,dt
\]

Aplicando isso ao nosso caso, obtemos:

\[
\frac{1}{h} \int_x^{x+h} f(t)\\,dt
\]

Como \( f \) é contínua em \( [x, x+h] \), o teorema do valor médio para integrais garante a existência de um ponto \( c \) entre \( x \) e \( x+h \) tal que:

\[
\int_x^{x+h} f(t)\\,dt = f\(c\)\\,h
\]

Portanto:

\[
\frac{F(x+h) - F(x)}{h} = f\(c\)
\]

Quando \( h \to 0 \), o ponto \( c \\to x \). Pela continuidade de \( f \), segue que:

\[
\lim_{h \to 0} \frac{F(x+h) - F(x)}{h} = f(x)
\]

o que prova \( F'(x) = f(x) \). Conceitualmente, esse teorema mostra que o acúmulo produz uma função cuja taxa de variação instantânea recupera a densidade original. Do ponto de vista geométrico, o Primeiro Teorema Fundamental interpreta a função:

\[
F(x) = \int_a^x f(t)\\,dt
\]

como área com sinal acumulada. A derivada \( F'(x) \) representa a taxa instantânea com que essa área cresce. Se \( f(x) > 0 \), a área aumenta e, se \( f(x) < 0 \), ela diminui.

![IMG. 1](svg/fundamental-theorem-of-calculus-1.svg)

> À medida que \(x\) se desloca para a direita, a área acumulada evolui continuamente, aumentando onde \(f(t)\) é positiva e diminuindo onde \(f(t)\) é negativa, de modo que o comportamento local da curva determina como \(F(x)\) varia.

## Extensão a limites de integração variáveis

O Primeiro Teorema Fundamental cobre o caso em que o limite superior de integração coincide com a variável \( x \) e o limite inferior é uma constante. Uma generalização natural surge quando ambos os limites dependem de \( x \) por meio de funções diferenciáveis \( a(x) \) e \( b(x) \). Considere a função:

\[
\Phi(x) = \int_{a(x)}^{b(x)} f(t)\\,dt
\]

onde \( f \) é contínua em um intervalo que contém a imagem de \( a(x) \) e \( b(x) \), e tanto \( a(x) \) quanto \( b(x) \) são diferenciáveis. A derivada de \( \Phi \) é dada por:

\[
\Phi'(x) = f(b(x))\\,b'(x) - f(a(x))\\,a'(x)
\]

Essa identidade é frequentemente chamada de regra de Leibniz para diferenciação sob o sinal de integral em sua forma mais simples. Ela se reduz ao Primeiro Teorema Fundamental quando \( a(x) = a \) é constante e \( b(x) = x \), pois nesse caso \( a'(x) = 0 \) e \( b'(x) = 1 \). Para justificar a fórmula, fixe uma constante \( c \) no domínio de \( f \) e decomponha a integral usando a propriedade de aditividade sobre intervalos adjacentes:

\[
\int_{a(x)}^{b(x)} f(t)\\,dt = \int_c^{b(x)} f(t)\\,dt - \int_c^{a(x)} f(t)\\,dt
\]

Defina a função auxiliar:

\[
F(u) = \int_c^u f(t)\\,dt
\]

Pelo Primeiro Teorema Fundamental, \( F'(u) = f(u) \). A função original pode então ser escrita como:

\[
\Phi(x) = F(b(x)) - F(a(x))
\]

Aplicando a regra da cadeia a cada termo, obtemos:

\[
\Phi'(x) = F'(b(x))\\,b'(x) - F'(a(x))\\,a'(x) = f(b(x))\\,b'(x) - f(a(x))\\,a'(x)
\]

que é a fórmula enunciada. Como aplicação, considere a função:

\[
\Phi(x) = \int_{x}^{x^2} \sin(t^2)\\,dt
\]

O integrando \( \sin(t^2) \) é contínuo em todo o \( \mathbb{R} \), e ambos os limites de integração são funções diferenciáveis de \( x \). O limite inferior é \( a(x) = x \), com derivada \( a'(x) = 1 \). O limite superior é \( b(x) = x^2 \), com derivada \( b'(x) = 2x \). Aplicando a regra de Leibniz:

\[
\Phi'(x) = \sin\!\left((x^2)^2\right) \cdot 2x - \sin(x^2) \cdot 1 = 2x\\,\sin(x^4) - \sin(x^2)
\]

O integrando \( \sin(t^2) \) não admite primitiva elementar, mas a derivada da integral é expressa em forma fechada apenas com a regra de Leibniz.

> A regra de Leibniz expressa um princípio de conservação: a taxa de variação de uma quantidade acumulada é igual à taxa com que a área entra pela fronteira superior móvel, menos a taxa com que a área sai pela fronteira inferior móvel. Cada fronteira contribui com o integrando avaliado naquele ponto, ponderado pela velocidade da própria fronteira.

## O Segundo Teorema Fundamental do Cálculo

Seja \( f \) contínua em \( [a,b] \), e suponha que \( F \) seja qualquer primitiva de \( f \), ou seja:

\[
F'(x) = f(x)
\]
\[
\int_a^b f(x)\\,dx = F(b) - F(a)
\]

Essa segunda afirmação converte o cálculo de uma integral definida na computação de uma diferença de valores da primitiva. Para ver a conexão estrutural com a primeira parte, defina:

\[
G(x) = \int_a^x f(t)\\,dt
\]

Pelo Primeiro Teorema Fundamental, \( G'(x) = f(x) \). Como \( F \) e \( G \) têm a mesma derivada, sua diferença é constante:

\[
F(x) = G(x) + c
\]

Avaliando em \( x = a \), obtemos:

\[
F(a) = G(a) + c
\]

Como \( G(a) = 0 \), obtemos \( c = F(a) \) e, portanto:

\[
G(x) = F(x) - F(a)
\]

Fazendo \( x = b \), obtemos:

\[
\int_a^b f(x)\\,dx = G(b) = F(b) - F(a)
\]

Assim, a integral definida mede a variação líquida de qualquer primitiva ao longo do intervalo. O Segundo Teorema Fundamental tem um lado geométrico que vale a pena destacar. Dada uma função contínua \( f \) em \( [a, b] \) e qualquer primitiva \( F \), a integral definida mede a área líquida com sinal entre o gráfico de \( f \) e o eixo horizontal. O teorema nos diz que essa área é igual a \( F(b) - F(a) \), nada mais do que a variação líquida de \( F \) ao longo do intervalo.

A construção não exige reconstruir a área pedaço por pedaço. A primitiva \( F \) já carrega essa informação dentro de si, acumulada continuamente. Basta avaliá-la nos dois extremos e tomar a diferença. Toda a geometria da curva entre \( a \) e \( b \) se reduz a uma única operação aritmética.

## Além da continuidade

As duas versões do Teorema Fundamental enunciadas nas seções anteriores baseiam-se na hipótese de que o integrando \( f \) é contínuo no intervalo fechado \( [a, b] \). Essa hipótese é suficiente, mas uma condição mais fraca basta para várias das conclusões. Examinamos agora quais propriedades da função de acumulação sobrevivem quando a continuidade é relaxada para a mera integrabilidade à Riemann.

Seja \( f \) integrável à Riemann em \( [a, b] \), e defina a função de acumulação:

\[
F(x) = \int_a^x f(t)\\,dt
\]

A função \( F \) está bem definida para todo \( x \in [a, b] \). Como \( f \) é integrável à Riemann, ela é, em particular, limitada no intervalo. Seja \( M \) uma cota superior para \( |f| \) em \( [a, b] \). Para quaisquer dois pontos \( x_1, x_2 \in [a, b] \) com \( x_1 < x_2 \), a estimativa padrão sobre a integral definida fornece:

\[
|F(x_2) - F(x_1)| = \left| \int_{x_1}^{x_2} f(t)\\,dt \right| \leq M\\,(x_2 - x_1)
\]

A desigualdade vale com \( |x_2 - x_1| \) no lugar de \( x_2 - x_1 \) por simetria. A função \( F \) é, portanto, lipschitziana em \( [a, b] \) com constante de Lipschitz \( M \), e a continuidade de Lipschitz implica continuidade comum no intervalo fechado. A continuidade de \( F \) é preservada sem qualquer hipótese de regularidade sobre \( f \) além da integrabilidade.

A diferenciabilidade de \( F \) é mais delicada. Em todo ponto \( x_0 \in (a, b) \) onde \( f \) é contínua, o argumento usado na prova do Primeiro Teorema Fundamental se aplica sem modificação, e obtemos \( F'(x_0) = f(x_0) \). Em um ponto de descontinuidade de \( f \), o quociente de diferenças de \( F \) pode não convergir, e a diferenciabilidade pode falhar.

Para tornar esse fenômeno explícito, considere a função sinal restrita ao intervalo \( [-1, 1] \):

\[
f(t) = \begin{cases} -1 & \text{if } t < 0 \\\\[6pt] 0 & \text{if } t = 0 \\\\[6pt] 1 & \text{if } t > 0 \end{cases}
\]

A função \( f \) é integrável à Riemann em \( [-1, 1] \), pois a única descontinuidade em \( t = 0 \) não afeta a integrabilidade. Calculamos a função de acumulação a partir do extremo esquerdo \( -1 \). Para \( x \in [-1, 0) \) o integrando é igual a \( -1 \) em todo o intervalo de integração, e obtemos:

\[
F(x) = \int_{-1}^{x} (-1)\\,dt = -x - 1
\]

Para \( x \in [0, 1] \) dividimos a integração em 0, de modo que:

\[
F(x) = \int_{-1}^{0} (-1)\\,dt + \int_{0}^{x} 1\\,dt = -1 + x
\]

As duas expressões coincidem em \( x = 0 \), onde ambas fornecem \( F(0) = -1 \), e a função resultante admite a forma compacta \( F(x) = |x| - 1 \). A função \( F \) é contínua em todo o intervalo \( [-1, 1] \), confirmando a conclusão obtida a partir da estimativa de Lipschitz. Em todo ponto \( x \neq 0 \), a derivada \( F'(x) \) existe e coincide com \( f(x) \), em concordância com o Primeiro Teorema Fundamental aplicado localmente. Na origem, as derivadas à esquerda e à direita de \( F \) assumem os valores \( -1 \) e \( +1 \), respectivamente, de modo que \( F \) não é diferenciável em \( x = 0 \), que é precisamente o ponto de descontinuidade de \( f \).

O Segundo Teorema Fundamental admite uma generalização no mesmo espírito. Suponha que \( f \) é integrável à Riemann em \( [a, b] \), e suponha que existe uma função \( F \) contínua em \( [a, b] \), diferenciável em \( (a, b) \), e que satisfaz \( F'(x) = f(x) \) em todo ponto de \( (a, b) \). Então a fórmula:

\[
\int_a^b f(x)\\,dx = F(b) - F(a)
\]

permanece válida. A hipótese é satisfeita, por exemplo, por integrandos contínuos por partes para os quais uma primitiva pode ser definida de forma consistente no intervalo fechado, colando as primitivas dos ramos contínuos.

> A continuidade do integrando é a condição suficiente mais simples para o Teorema Fundamental. O princípio geral subjacente ao resultado pode ser enunciado em termos de regularidade: a integração eleva a regularidade em um grau. Um integrando limitado e integrável à Riemann produz uma primitiva lipschitziana, um integrando contínuo produz uma primitiva diferenciável, e um integrando de classe \( C^k \) produz uma primitiva de classe \( C^{k+1} \).

## Exemplo 1

Considere a seguinte integral:

\[
\int_0^1 3x^2\\,dx
\]

Uma primitiva de \( 3x^2 \) é \( F(x) = x^3 \). Pelo Segundo Teorema Fundamental, temos:

\[
\int_0^1 3x^2\\,dx = F(1) - F(0) = 1^3 - 0^3 = 1
\]

A área sob a curva \( 3x^2 \) no intervalo \([0, 1]\) é, portanto, exatamente 1, obtida pela avaliação de uma primitiva nos extremos, sem qualquer argumento geométrico.

Como segunda ilustração, defina:

\[
H(x) = \int_1^x \ln t\\,dt
\]

Observe que \( H(1) = 0 \), pois a integral sobre um intervalo degenerado é zero. Como \( \ln t \) é contínua para \( t > 0 \), a função \( H \) está definida para \( x > 0 \), e o Primeiro Teorema Fundamental implica:

\[
H'(x) = \ln x
\]

A derivada da função de acumulação recupera exatamente o integrando, confirmando que integração e diferenciação são operações inversas no sentido preciso estabelecido pelo teorema.

## Exemplo 2

Aplique o Primeiro Teorema Fundamental do Cálculo para encontrar a seguinte derivada:

\[
\frac{d}{dx} \int_1^x e^{-t^2}\\,dt
\]

+ O integrando aqui é \( f(t) = e^{-t^2} \), uma função contínua em todo o \( \mathbb{R} \).
+ O limite inferior de integração é a constante 1, e o limite superior é a variável \( x \).

Esse é precisamente o cenário do Primeiro Teorema Fundamental: se \( F(x) = \int_a^x f(t)\\,dt \), então \( F'(x) = f(x) \). Aplicando isso diretamente, obtemos:

\[
\frac{d}{dx} \int_1^x e^{-t^2}\\,dt = e^{-x^2}
\]

O resultado segue imediatamente do teorema, sem necessidade de integração.

> A derivada da função de acumulação recupera o integrando avaliado em \( x \). Observe que \( e^{-t^2} \) não tem primitiva em forma fechada em termos de funções elementares, mas o Primeiro Teorema Fundamental nos permite diferenciar a integral sem nunca calculá-la explicitamente.
