# Números Complexos na Forma Trigonométrica


## Definição

A forma algébrica \( z = a + bi \) representa um número complexo por meio de suas componentes real e imaginária diretamente. Todo número complexo não nulo também pode ser descrito por duas grandezas geométricas: sua distância até a origem e sua posição angular no plano complexo. Isso leva à forma trigonométrica de um número complexo:

\[z = r (\cos\theta + i\sin\theta)\]

- \( r = |z| = \sqrt{a^2 + b^2} \) é o módulo, que representa a distância de \( z \) até a origem no plano complexo.
- \( \theta = \arg(z) \) é o argumento, o ângulo em radianos entre o eixo real positivo e o vetor que representa \( z \).

Como o ponto \( z = (a, b) \) está no plano complexo a uma distância \( r \) da origem, e \( \theta \) é o ângulo que ele forma com o eixo real positivo, as componentes real e imaginária podem ser expressas por meio das definições de seno e cosseno em um triângulo retângulo. As projeções sobre os dois eixos são as seguintes.

![Plano complexo com a forma trigonométrica](svg/complex-plane.svg)

\[\overline{OA} = \overline{OP} \cdot \cos(\theta) = r \cos(\theta)\]
\[\overline{OB} = \overline{OP} \cdot \sin(\theta) = r \sin(\theta)\]

Ou seja, \( a = r\cos(\theta) \) e \( b = r\sin(\theta) \). Substituindo essas expressões na forma algébrica de um número complexo, obtém-se sua representação trigonométrica.

\[
\begin{align}
z = (a, b) &= a + ib \\\\[6pt]
           &= r \cos(\theta) + i r \sin(\theta) \\\\[6pt]
           &= r [\cos(\theta) + i \sin(\theta)] \\\\[6pt]
\end{align}
\]


O conjugado \( \bar{z} \) de um número complexo \( z \) na forma trigonométrica é obtido substituindo \( \theta \) por \( -\theta \), o que corresponde geometricamente a refletir \( z \) em relação ao eixo real. Como o cosseno é uma função par e o seno é ímpar, o resultado assume a seguinte forma.

\[\bar{z} = r (\cos\theta - i\sin\theta)\]

> Veja também como expressar um número complexo em sua forma exponencial.

## Operações

Dados dois números complexos na forma trigonométrica:

\[z_1 = r_1 [\cos(\theta_1) + i \sin(\theta_1)]\]
\[z_2 = r_2 [\cos(\theta_2) + i \sin(\theta_2)]\]

o produto deles é outro número complexo cujo módulo é o produto dos módulos e cujo argumento é a soma dos argumentos. A fórmula da multiplicação é a seguinte.

\[z_1 z_2 = r_1 r_2 [\cos(\theta_1 + \theta_2) + i \sin(\theta_1 + \theta_2)]\]

Geometricamente, multiplicar dois números complexos corresponde a escalar suas distâncias até a origem pelo produto de seus módulos e girar o resultado pela soma de seus argumentos, combinando uma dilatação e uma rotação em uma única operação.

> Essa interpretação se estende naturalmente a potências inteiras por meio do Teorema de De Moivre.


O quociente de dois números complexos na forma trigonométrica, definido para \( z_2 \neq 0 \), segue uma regra simétrica: o módulo do resultado é a razão dos módulos, e o argumento é a diferença dos argumentos.

\[\frac{z_1}{z_2} = \frac{r_1}{r_2} \left[ \cos(\theta_1 - \theta_2) + i\sin(\theta_1 - \theta_2) \right]\]


A adição não admite uma fórmula igualmente compacta. A abordagem mais direta é converter ambos os números para a forma algébrica, somar suas partes real e imaginária separadamente e, em seguida, converter o resultado de volta para a forma trigonométrica, se necessário. As partes real e imaginária da soma são as seguintes.

\[x = r_1\cos\theta_1 + r_2\cos\theta_2\]
\[y = r_1\sin\theta_1 + r_2\sin\theta_2\]

A soma \( z_1 + z_2 \) é então expressa na forma algébrica como \( x + iy \). Para recuperar a forma trigonométrica, calculam-se o módulo e o argumento do resultado. O módulo é dado pelo seguinte.

\[r = \sqrt{x^2 + y^2}\]

O argumento exige atenção ao quadrante do ponto \( (x, y) \) no plano complexo. Quando \( x > 0 \), tem-se o seguinte.

\[\theta = \arctan\\!\left(\frac{y}{x}\right)\]

Quando \( x < 0 \), uma correção de \( \pm\pi \) deve ser aplicada dependendo do sinal de \( y \), e quando \( x = 0 \) o argumento é \( \pm\pi/2 \) de acordo com o sinal de \( y \).

## Módulo e argumento

O módulo \( r \) de um número complexo representa sua distância até a origem no plano complexo. Ele é calculado pelo teorema de Pitágoras aplicado às componentes real e imaginária, e seu valor é sempre não negativo.

\[r = |z| = \sqrt{a^2 + b^2} \geq 0\]

Como o módulo mede um comprimento geométrico, ele não pode ser negativo. Quando \( r = 0 \), o único número complexo que satisfaz essa condição é \( z = 0 \), que corresponde à origem do plano complexo. Nesse caso, não há componente direcional e o argumento \( \theta \) é indefinido. Para todo número complexo não nulo, o módulo é estritamente positivo, ou seja, \( r > 0 \).


O argumento \( \theta \) de um número complexo descreve sua posição angular no plano complexo, medida em radianos a partir do eixo real positivo. Diferentemente do módulo, que é determinado de forma única, o argumento não é único: dois ângulos que diferem por um múltiplo inteiro de \( 2\pi \) descrevem a mesma direção e, portanto, o mesmo número complexo. Mais precisamente, para qualquer \( k \in \mathbb{Z} \), os ângulos \( \theta \) e \( \theta + 2k\pi \) correspondem ao mesmo ponto no plano complexo. Isso costuma ser escrito na seguinte forma compacta:

\[\arg(z) = \theta + 2k\pi, \quad k \in \mathbb{Z}\]

Para obter um representante único, costuma-se escolher o argumento principal, denotado \( \text{Arg}(z), \) que é o valor de \( \theta \) pertencente ao intervalo abaixo.

\[-\pi < \theta \leq \pi\]

Nessa convenção, os ângulos são medidos no sentido anti-horário a partir do eixo real positivo, com valores negativos correspondendo a direções abaixo dele. Uma convenção alternativa, comum na engenharia e na matemática aplicada, restringe o argumento ao intervalo abaixo.

\[0 \leq \theta < 2\pi\]

Nesse caso, todos os argumentos são tomados como não negativos. Ambas as convenções são igualmente válidas; a escolha depende do contexto. Independentemente da convenção adotada, o argumento de \( z = 0 \) permanece indefinido, pois a origem não carrega informação direcional.

## Como expressar um número complexo na forma trigonométrica

- Dado um número complexo \( z = a + bi \), calcule seu módulo usando a seguinte fórmula.
  \[r = \sqrt{a^2 + b^2}\]
- Determine o argumento \( \theta \) identificando o quadrante do ponto \( (a, b) \) no plano complexo. Quando \( a > 0 \), o argumento é dado pelo seguinte.
  \[\theta = \arctan\\!\left(\frac{b}{a}\right)\]
  Quando \( a < 0 \), uma correção de \( \pm\pi \) deve ser adicionada dependendo do sinal de \( b \). Quando \( a = 0 \) o argumento é \( \pi/2 \) se \( b > 0 \) e \( -\pi/2 \) se \( b < 0 \).
- Substitua \( r \) e \( \theta \) na forma trigonométrica.
  \[z = r (\cos \theta + i \sin \theta)\]

## Exemplo

Considere o número complexo \( z = 1 + i \) e sua conversão para a forma trigonométrica. O módulo é calculado aplicando a definição diretamente. Como \( a = 1 \) e \( b = 1 \), obtém-se o seguinte:

\[r = \sqrt{a^2 + b^2} = \sqrt{1^2 + 1^2} = \sqrt{2}\]

Para determinar o argumento, observe que o ponto \( (1, 1) \) está no primeiro quadrante do plano complexo, onde ambas as componentes são positivas. Como \( a > 0 \), o argumento é dado pelo arco-tangente da razão \( b/a \). Substituindo os valores, obtém-se o seguinte:

\[\theta = \arctan\\!\left(\frac{b}{a}\right) = \arctan\\!\left(\frac{1}{1}\right) = \arctan(1) = \frac{\pi}{4}\]

Esse resultado é consistente com a geometria da situação: o número complexo \( 1 + i \) está sobre a bissetriz do primeiro quadrante, que forma um ângulo de \( \pi/4 \) radianos com o eixo real positivo.

Substituindo \( r = \sqrt{2} \) e \( \theta = \dfrac{\pi}{4} \) na forma trigonométrica, obtém-se o resultado final.

O número complexo \( 1 + i \) em sua forma trigonométrica é:

\[z = \sqrt{2} \left(\cos\frac{\pi}{4} + i\sin\frac{\pi}{4} \right)\]
