# Seno e cosseno hiperbólicos


## Introdução ao seno e cosseno hiperbólicos

Vimos que o seno de um ângulo pode ser introduzido geometricamente observando como um ponto se move ao longo do círculo trigonométrico. O seno hiperbólico, por sua vez, é obtido relacionando um ponto no ramo direito da hipérbole equilátera:

\[
X^{2} - Y^{2} = 1
\]

à área de um setor hiperbólico correspondente. Para qualquer valor real \(x\), selecionamos um ponto:

\[
P(X_{P},\\, Y_{P})
\]

no ramo com \(X>0\) tal que a área com sinal delimitada pelo eixo \(OX\), pelo segmento que vai da origem até \(P\) e pela porção da hipérbole entre \((1,0)\) e \(P\) seja igual a \(x/2\).

A noção de área com sinal permite acomodar tanto valores positivos quanto negativos de forma contínua: quando \(x>0\) o setor está no primeiro quadrante, enquanto para \(x<0\) ele se estende ao quarto quadrante, sem quebrar a correspondência entre o parâmetro \(x\) e a posição de \(P\). Uma vez determinado esse ponto, o seno hiperbólico de \(x\) é simplesmente sua coordenada vertical:

\[
\sinh(x) := Y_{P}
\]

De modo análogo ao que acabamos de mostrar para o seno hiperbólico, podemos introduzir o cosseno hiperbólico observando a mesma hipérbole equilátera. Uma vez identificado o ponto:
\[
P(X_{P},\\, Y_{P})
\]
como aquele correspondente a um setor hiperbólico com sinal de área \(x/2\), o cosseno hiperbólico de \(x\) é definido simplesmente como sua coordenada horizontal.

Enquanto \(\sinh(x)\) reflete o quanto o ponto sobe ou desce ao longo do ramo da hipérbole, \(\cosh(x)\) captura sua posição horizontal:

\[
\cosh(x) := X_{P}
\]

Nessa interpretação geométrica, o par \(\bigl(\cosh(x),\, \sinh(x)\bigr)\) representa as coordenadas do único ponto \(P\) que produz o setor \(A\) atribuído.

![Hipérbole com cosh e sinh](svg/hyperbolic-functions.svg)

## Identidade fundamental hiperbólica

O seno hiperbólico e o cosseno hiperbólico satisfazem uma relação que desempenha um papel análogo ao da identidade fundamental. Essa relação é conhecida como identidade fundamental hiperbólica:

\[
\cosh^{2} x - \sinh^{2} x = 1
\]

Do ponto de vista geométrico, essa igualdade expressa o fato de que o ponto \(\bigl(\cosh(x),\\, \sinh(x)\bigr)\) está exatamente no ramo direito da hipérbole equilátera:

\[
X^{2} - Y^{2} = 1
\]

Aqui a coordenada horizontal \(\cosh(x)\) e a coordenada vertical \(\sinh(x)\) desempenham papéis semelhantes aos dos catetos adjacente e oposto no contexto do círculo trigonométrico, mas a geometria é governada por uma hipérbole em vez de um círculo. A identidade surge dessa construção: as coordenadas do ponto devem satisfazer a equação que define a hipérbole, e é precisamente isso que leva a \(\cosh^{2} x - \sinh^{2} x = 1\).

## Identidades hiperbólicas

+ \[
\text{1. } \quad \sinh(2x) = 2\\,\sinh(x)\\,\cosh(x)
\]

+ \[
\text{2. } \quad \cosh(2x)
= 1 + 2\\,\sinh^{2}(x)
\]

+ \[
\text{3. } \quad \sinh(x+y)
= \sinh(x)\cosh(y) + \cosh(x)\sinh(y)
\]

+ \[
\text{4. } \quad \cosh(x+y)
= \cosh(x)\cosh(y) + \sinh(x)\sinh(y)
\]

+ \[
\text{5. } \quad \sinh(x-y)
= \sinh(x)\cosh(y) - \cosh(x)\sinh(y)
\]

+ \[
\text{6. } \quad \cosh(x-y)
= \cosh(x)\cosh(y) - \sinh(x)\sinh(y)
\]

> Cada identidade reflete a profunda simetria algébrica das funções hiperbólicas. Suas fórmulas de soma e de arco duplo acompanham de perto o caso circular, mas seguem a geometria da hipérbole equilátera, em que \(\cosh(x)\) e \(\sinh(x)\) surgem como as coordenadas do ponto associado a um setor hiperbólico.

## Expressão analítica do seno hiperbólico

Uma primeira dedução vem diretamente da função exponencial. Se observarmos como \(e^{x}\) e \(e^{-x}\) se comportam, notamos que elas se separam naturalmente em uma parte simétrica e uma parte antissimétrica. Escrevendo-as como:

\[e^{x} = \cosh(x) + \sinh(x)\]
\[e^{-x} = \cosh(x) - \sinh(x)\]

podemos tratar essas duas expressões como um sistema simples nas incógnitas \(\cosh(x)\) e \(\sinh(x)\). Subtraindo uma equação da outra, isolamos a componente antissimétrica, obtendo:

\[
e^{x} - e^{-x} = 2\\,\sinh(x)
\]

e, portanto:

\[
\sinh(x) = \frac{e^{x} - e^{-x}}{2}
\]


Uma forma complementar de obter a mesma fórmula é voltar à geometria. O ponto \((\cosh(x), \sinh(x))\) pertence à hipérbole equilátera:

\[
X^{2} - Y^{2} = 1
\]

Como já sabemos que a coordenada horizontal satisfaz:

\[
X = \cosh(x) = \frac{e^{x} + e^{-x}}{2}
\]

podemos substituir essa expressão diretamente na equação da hipérbole e resolver para \(Y\). Temos:

\[
\\begin{aligned}
Y^{2} &= X^{2} - 1 \\
&= \left(\frac{e^{x} + e^{-x}}{2}\right)^{2} - 1
\end{aligned}
\]

Expandindo o quadrado e simplificando, chegamos a:

\[
Y^{2}
= \left(\frac{e^{x} - e^{-x}}{2}\right)^{2}
\]

Extrair a raiz quadrada exige atenção ao sinal de \(Y\).

+ Se \(x > 0\), o ponto está no primeiro quadrante e \(Y\) é positivo.  
+ Se \(x < 0\), ele está no quarto quadrante e \(Y\) é negativo.

Em ambos os casos, a escolha correta é:
\[
Y = \frac{e^{x} - e^{-x}}{2}
\]

Assim, a expressão analítica surge naturalmente da geometria da hipérbole:

\[
\sinh(x) = \frac{e^{x} - e^{-x}}{2}
\]

## Expressão analítica do cosseno hiperbólico

Em comparação com a dedução do seno hiperbólico, há outra forma de obter a expressão analítica do cosseno hiperbólico, e ela surge diretamente da construção geométrica clássica. Nessa abordagem, partimos do cálculo da área com sinal \(A\) do setor hiperbólico no ramo direito da hipérbole equilátera. A integral que descreve essa área leva à relação:

\[
A = \frac{1}{2}\\,\ln\\!\bigl(X + \sqrt{X^{2}-1}\bigr)
\]

Isso motiva a introdução do parâmetro hiperbólico \(x\), definido de modo que dependa apenas da coordenada horizontal \(X\):

\[
x = \ln\\!\bigl(X + \sqrt{X^{2}-1}\bigr) = 2A
\]

Uma vez estabelecido esse vínculo entre a área do setor e a coordenada \(X\), podemos inverter a relação para expressar \(X\) em termos de \(x\). Exponenciando, obtemos:

\[
X + \sqrt{X^{2}-1} = e^{x}
\]

e daqui isolamos a raiz quadrada:

\[
\sqrt{X^{2}-1} = e^{x} - X
\]

Elevando ambos os lados ao quadrado e simplificando a expressão resultante, mostra-se que a solução admissível deve satisfazer:

\[
X = \frac{e^{x} + e^{-x}}{2}
\]

Esse valor é, portanto, tomado como a definição analítica do cosseno hiperbólico:

\[
\cosh(x) = \frac{e^{x} + e^{-x}}{2}
\]

## Definições analíticas hiperbólicas

+ \[
\text{1. } \quad \sinh(x)
= \frac{e^{x} - e^{-x}}{2}
\]

+ \[
\text{2. } \quad \cosh(x)
= \frac{e^{x} + e^{-x}}{2}
\]

> Essas definições analíticas expressam o seno e o cosseno hiperbólicos diretamente em termos da função exponencial. Sua simetria decorre da estrutura da hipérbole equilátera.

## Função seno e cosseno hiperbólicos

A função seno hiperbólico \(f(x) = \sinh(x)\) associa a cada número real \(x\) um valor derivado da função exponencial. Diferentemente do seno circular, ela não oscila: seu gráfico cresce exponencialmente para valores de \(x\) muito positivos ou muito negativos, cruzando a origem com coeficiente angular 1. A função \(f(x) = \sinh(x)\) está definida para todos os números reais, e sua imagem também abrange toda a reta real.

+ Domínio: \(x \in \mathbb{R}\)  
+ Imagem: \(y \in \mathbb{R}\)  
+ Periodicidade: não é periódica; cresce exponencialmente à medida que \(|x|\) aumenta  
+ Paridade: ímpar, \(\sinh(-x) = -\sinh(x)\)


A função cosseno hiperbólico \(f(x) = \cosh(x)\) atribui a cada número real \(x\) um valor obtido da parte simétrica da função exponencial. Diferentemente do cosseno circular, ela não é periódica: seu gráfico tem um mínimo em \(x = 0\), onde \(\cosh(0) = 1\), e cresce exponencialmente à medida que o valor absoluto de \(x\) aumenta. A função \(f(x) = \cosh(x)\) está definida para todos os números reais, e sua imagem é dada por \(\cosh(x) \geq 1\).

+ Domínio: \( x \in \mathbb{R} \)  
+ Imagem: \( y \in \mathbb{R} : y \geq 1 \)  
+ Periodicidade: não é periódica; cresce exponencialmente à medida que \(|x|\) aumenta  
+ Paridade: par, \(\cosh(-x) = \cosh(x)\)

## Relação com o seno e o cosseno circulares

O seno e o cosseno hiperbólicos têm origem na geometria da hipérbole equilátera:
\[
x^{2} - y^{2} = 1
\]
em que um setor hiperbólico determina um parâmetro \(x\). O ponto da hipérbole associado a essa área tem coordenadas:

\[
X_{P} = \cosh(x) = \frac{e^{x} + e^{-x}}{2}
\]
\[
Y_{P} = \sinh(x) = \frac{e^{x} - e^{-x}}{2}
\]

No contexto circular, as grandezas correspondentes surgem do círculo trigonométrico de raio 1, em que um ângulo central \( \theta \) determina o seno e o cosseno circulares, identificados pelo ponto:
\[
P(X_{P}, Y_{P}) = P(\cos\theta,\\, \sin\theta)
\]

> Ambas as construções seguem a mesma ideia básica: seja em um círculo ou em uma hipérbole, um setor seleciona um ponto na curva. No caso circular, isso leva ao seno e ao cosseno já conhecidos, enquanto no caso hiperbólico resulta no seno e no cosseno hiperbólicos, que espelham o comportamento circular, mas dentro da geometria da hipérbole.
