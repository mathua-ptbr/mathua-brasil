# Círculo trigonométrico


## Definição

O círculo trigonométrico (ou ciclo trigonométrico) é um círculo de raio um centrado na origem do plano cartesiano. Ele serve como referência geométrica para representar ângulos e suas posições, oferecendo uma maneira precisa de descrever rotação, orientação e a relação entre pontos do círculo à medida que um ângulo varia. Em termos formais, considere um círculo de raio unitário centrado na origem \( O \), e seja \( P \) um ponto do círculo. O segmento \( \overline{OP} \), que tem comprimento um, forma um ângulo \( \theta \) com o semieixo positivo \( x \), e \( R \) denota o pé da perpendicular baixada de \( P \) até o eixo \( x \).

Por convenção, o sentido anti-horário recebe sinal positivo e o sentido horário, sinal negativo. O ângulo \( \theta \) é, portanto, positivo quando \( P \) é alcançado movendo-se no sentido anti-horário a partir do semieixo positivo \( x \), e negativo caso contrário.

![Círculo trigonométrico com ângulos notáveis](svg/unit-circle-labeled.svg)

Seja \( S \) o ponto \( (1, 0) \) em que o círculo trigonométrico encontra o semieixo positivo \( x \), e seja \( T \) o ponto em que a reta que passa por \( O \) e \( P \) intersecta a reta tangente vertical ao círculo em \( S \).

- O comprimento do segmento vertical \( \overline{PR} \) é igual ao seno do ângulo \( \theta \).
- O comprimento do segmento horizontal \( \overline{OR} \) é igual ao cosseno do ângulo \( \theta \).
- O comprimento do segmento vertical \( \overline{ST} \) é igual à tangente do ângulo \( \theta \).

## Identidade trigonométrica fundamental

Uma vez introduzidas as noções de seno e cosseno por meio da geometria do círculo trigonométrico, sua relação torna-se evidente. Se um ponto \( P \) está sobre o círculo trigonométrico e o segmento \( \overline{OP} \) forma um ângulo \( \theta \) com o semieixo positivo \( x \), o triângulo retângulo com vértices em \( O \), \( R \) e \( P \) tem hipotenusa de comprimento 1, cateto horizontal de comprimento \( \cos\theta \) e cateto vertical de comprimento \( \sin\theta \). Aplicando o teorema de Pitágoras a esse triângulo, obtém-se a seguinte identidade:

\[
\sin^2\theta + \cos^2\theta = 1
\]

Essa relação vale para todo ângulo \( \theta \), independentemente da posição de \( P \) no círculo. Em termos analíticos, ela expressa o fato de que o ponto \( (\cos\theta, \sin\theta) \) sempre está sobre o círculo trigonométrico, cuja equação é a seguinte:

\[
x^{2} + y^{2} = 1
\]

Invertendo a perspectiva, todo ponto do círculo trigonométrico pode ser escrito na forma \( (\cos\theta, \sin\theta) \) para algum ângulo \( \theta \), o que é a representação paramétrica do círculo.

-  - -
## Ângulos no círculo trigonométrico

Considere um ponto \( P \) sobre o círculo trigonométrico. Sua posição é identificada de modo único pelo ângulo \( \theta \) formado entre o semieixo positivo \( x \) e o segmento \( \overline{OP} \), em que \( O \) denota a origem. O ângulo é medido no sentido anti-horário a partir do semieixo positivo \( x \), seguindo a convenção padrão.

Os ângulos são tipicamente expressos em graus segundo o sistema sexagesimal, no qual uma volta completa corresponde a \( 360^\circ \). Como o círculo é uma curva fechada, girar \( 360^\circ \) retorna o ponto \( P \) à sua posição original, de modo que os ângulos são naturalmente definidos módulo \( 360^\circ \). Como consequência, valores que excedem \( 360^\circ \) representam rotações envolvendo uma ou mais voltas completas, enquanto valores negativos indicam rotação no sentido horário. Por exemplo:

- \( 450^\circ \) representa uma volta completa (\( 360^\circ \)) mais \( 90^\circ \) adicionais.
- \( -90^\circ \) corresponde a um quarto de volta no sentido horário.

## Comprimento de arco e radianos

Seja \( A \) o ponto em que o semieixo positivo \( x \) intersecta o círculo trigonométrico, e seja \( P \) um ponto qualquer do círculo trigonométrico. O ponto \( P \) pode ser identificado de modo único pelo comprimento do arco de \( A \) até \( P \), medido no sentido anti-horário ao longo do círculo trigonométrico.

O comprimento máximo de tal arco, correspondente a uma volta completa, é \( 2\pi \). Como no caso dos graus, comprimentos de arco maiores que \( 2\pi \) representam múltiplas voltas completas, enquanto valores negativos correspondem ao movimento no sentido horário.

Esse comprimento de arco é chamado de medida em radianos do ângulo \( \angle AOP \) e, como as rotações são periódicas, é definido módulo \( 2\pi \). Para converter um ângulo de graus para radianos, multiplica-se sua medida em graus pelo fator \( \pi/180 \). Por exemplo, o ângulo \( \theta = 30^\circ \) corresponde à seguinte medida em radianos.
\[
\theta = 30 \times \frac{\pi}{180} = \frac{\pi}{6}
\]

## Coordenadas cartesianas e representação paramétrica

O círculo trigonométrico admite uma representação paramétrica natural no sistema de coordenadas cartesianas. Qualquer ponto \( P \) do círculo é determinado de modo único pelo ângulo \( \theta \) formado entre o semieixo positivo \( x \) e o segmento \( \overline{OP} \). À medida que \( \theta \) percorre \( [0, 2\pi) \), o ponto \( P \) traça o círculo exatamente uma vez, e a correspondência é expressa pelas seguintes equações paramétricas.
\[
\begin{align}
x &= \cos\theta \\\\[6pt]
y &= \sin\theta \\\\[6pt]
\end{align}
\]
Quando \( \theta \) percorre todo o \( \mathbb{R} \), o mesmo ponto pode ser alcançado múltiplas vezes, refletindo a periodicidade das funções trigonométricas. Substituindo as expressões paramétricas na equação \( x^2 + y^2 = 1 \), recupera-se a identidade trigonométrica fundamental \( \sin^2\theta + \cos^2\theta = 1 \), confirmando que todo ponto dessa forma está sobre o círculo trigonométrico.

Como exemplo, considere o ângulo \( \theta = \pi/3 \). As equações paramétricas fornecem os seguintes valores.

\[\cos\frac{\pi}{3} = \frac{1}{2}\]
\[\sin\frac{\pi}{3} = \frac{\sqrt{3}}{2}\]

O ponto correspondente no círculo trigonométrico é, portanto:
\[ P\\!\left(\frac{1}{2},\\, \frac{\sqrt{3}}{2}\right) \]

Pode-se verificar diretamente que:

\[ \left(\frac{1}{2}\right)^2 + \left(\frac{\sqrt{3}}{2}\right)^2 = \frac{1}{4} + \frac{3}{4} = 1 \]

## Natureza periódica da parametrização

A representação paramétrica do círculo trigonométrico reflete uma propriedade fundamental das
funções trigonométricas: como o círculo é uma curva fechada, completar uma volta completa de
\( 2\pi \) radianos retorna o ponto \( P \) à sua posição original. Como consequência,
adicionar qualquer múltiplo inteiro de \( 2\pi \) ao ângulo \( \theta \) deixa o
ponto correspondente no círculo inalterado. Isso é expresso pela seguinte identidade:

\[
(\cos(\theta + 2k\pi),\\, \sin(\theta + 2k\pi)) = (\cos\theta,\\, \sin\theta)
\]

para todo inteiro \( k \in \mathbb{Z} \). Em particular, isso significa que a parametrização por \( \theta \in \mathbb{R} \) não é injetora: infinitos valores de \( \theta \)  correspondem ao mesmo ponto do círculo, e uma correspondência bijetora é recuperada apenas restringindo \( \theta \) a um intervalo de comprimento \( 2\pi \), como \( [0, 2\pi) \).

Esse comportamento periódico é uma propriedade definidora do seno e do cosseno, que a herdam diretamente da geometria do círculo trigonométrico.

## Ângulos notáveis e suas coordenadas

Alguns ângulos aparecem com frequência em trigonometria. Nesses valores de \(\theta\), o seno e o cosseno podem ser calculados por meio de argumentos geométricos elementares, sem necessidade de aproximação numérica. A tabela abaixo lista as coordenadas correspondentes \((\cos\theta, \sin\theta)\) para os ângulos mais comuns.

\[
\begin{align}
\theta &= 0 &\quad& \cos 0 = 1 &\quad& \sin 0 = 0 \\\\[6pt]
\theta &= \frac{\pi}{6} &\quad& \cos\frac{\pi}{6} = \frac{\sqrt{3}}{2} &\quad& \sin\frac{\pi}{6} = \frac{1}{2} \\\\[6pt]
\theta &= \frac{\pi}{4} &\quad& \cos\frac{\pi}{4} = \frac{\sqrt{2}}{2} &\quad& \sin\frac{\pi}{4} = \frac{\sqrt{2}}{2} \\\\[6pt]
\theta &= \frac{\pi}{3} &\quad& \cos\frac{\pi}{3} = \frac{1}{2} &\quad& \sin\frac{\pi}{3} = \frac{\sqrt{3}}{2} \\\\[6pt]
\theta &= \frac{\pi}{2} &\quad& \cos\frac{\pi}{2} = 0 &\quad& \sin\frac{\pi}{2} = 1 \\\\[6pt]
\theta &= \pi &\quad& \cos\pi = -1 &\quad& \sin\pi = 0 \\\\[6pt]
\theta &= \frac{3\pi}{2} &\quad& \cos\frac{3\pi}{2} = 0 &\quad& \sin\frac{3\pi}{2} = -1
\end{align}
\]

Os valores em \(\theta = \pi/4\) decorrem de uma única observação: um triângulo retângulo isósceles inscrito no círculo trigonométrico tem catetos iguais, de modo que \( \cos(\pi/4) = \sin(\pi/4) = \sqrt{2}/2 \) Os valores em \(\theta = \pi/6\) e \(\theta = \pi/3\) vêm, em vez disso, da geometria do triângulo equilátero, cujos ângulos internos são todos iguais a \(\pi/3\).

## O círculo trigonométrico e os números complexos

O círculo trigonométrico admite uma interpretação natural no contexto dos números complexos. Lembre-se de que um número complexo \( z = x + iy \) pode ser representado como um ponto \( (x, y) \) no plano cartesiano. O módulo de \( z \) é definido como \( |z| = \sqrt{x^2 + y^2} \), de modo que a condição \( |z| = 1 \) descreve precisamente o conjunto dos números complexos que estão sobre o círculo trigonométrico. Pela representação paramétrica estabelecida acima, todo número desse tipo pode ser escrito na forma:

 \[ z = \cos\theta + i\sin\theta \]

para algum ângulo \( \theta \). Essa expressão coincide com a forma exponencial de um número complexo, dada pela fórmula de Euler:

\[
e^{i\theta} = \cos\theta + i\sin\theta
\]

O círculo trigonométrico é, portanto, o conjunto de todos os números complexos da forma \( e^{i\theta} \)
à medida que \( \theta \) percorre \( \mathbb{R} \), ou, equivalentemente, o conjunto
\( \{z \in \mathbb{C} : |z| = 1\} \). A multiplicação de dois desses números corresponde
geometricamente a uma rotação: se \( z_1 = e^{i\alpha} \) e \( z_2 = e^{i\beta} \),
então \( z_1 z_2 = e^{i(\alpha+\beta)} \), que é o ponto obtido ao rotacionar
\( z_1 \) pelo ângulo \( \beta \). Essa interpretação geométrica está na base tanto
do teorema de De Moivre quanto do estudo das raízes da unidade.
