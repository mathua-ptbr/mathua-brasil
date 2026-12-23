# Vetores


## Representação geométrica

Um vetor é uma grandeza caracterizada tanto por um módulo quanto por uma direção, em contraste com um escalar, que é descrito apenas pelo módulo. Essa distinção surge naturalmente na geometria e na física, onde grandezas como deslocamento, velocidade e força exigem informação direcional que um único número real não consegue codificar.

O tratamento formal desenvolvido aqui é algébrico e se aplica a vetores nos espaços euclidianos \(\mathbb{R}^2\) e \(\mathbb{R}^3\), que são suficientes para a maioria das aplicações básicas em cálculo, geometria e mecânica. Um vetor no plano ou no espaço tridimensional é representado como um segmento de reta orientado, isto é, um segmento com um ponto inicial e um ponto terminal especificados. A direção do segmento indica a orientação do vetor, e seu comprimento representa o módulo.

Dois segmentos orientados que têm o mesmo comprimento e a mesma direção são considerados como representando o mesmo vetor, independentemente de sua posição no espaço. Essa equivalência é a base da noção de vetor livre, que é inteiramente caracterizado por sua direção e seu módulo, independentemente de onde é desenhado.

É padrão denotar vetores usando letras em negrito, como \(\mathbf{v}\), ou alternativamente com a notação de seta \(\vec{v}\). O vetor nulo, denotado por \(\mathbf{0}\), tem módulo zero e nenhuma direção definida; ele desempenha o papel de elemento neutro aditivo na aritmética vetorial.

![Vector arrow in plane](svg/vector-arrow.svg)

## Componentes e representação em coordenadas

Em um sistema de coordenadas cartesianas, todo vetor em \(\mathbb{R}^n\) pode ser expresso em termos de suas componentes ao longo dos eixos coordenados. Um vetor \(\mathbf{v}\) em \(\mathbb{R}^2\) é escrito como um par ordenado:

\[\mathbf{v} = (v_1,\ v_2) \in \mathbb{R}^2\]

Um vetor em \(\mathbb{R}^3\) é escrito como uma tripla ordenada.

\[ \mathbf{v} = (v_1,\ v_2,\ v_3) \in \mathbb{R}^3\]

Os números reais \(v_1, v_2, v_3\) são chamados de componentes de \(\mathbf{v}\) em relação ao sistema de coordenadas escolhido. Os vetores da base canônica em \(\mathbb{R}^3\) são definidos como segue.

\[
\mathbf{i} = (1,\ 0,\ 0) \qquad \mathbf{j} = (0,\ 1,\ 0) \qquad \mathbf{k} = (0,\ 0,\ 1)
\]

Todo vetor em \(\mathbb{R}^3\) pode ser expresso como uma combinação linear desses vetores da base.

\[
\mathbf{v} = v_1\,\mathbf{i} + v_2\,\mathbf{j} + v_3\,\mathbf{k}
\]
Nessa expressão, cada coeficiente escalar seleciona a contribuição do vetor da base correspondente: \(v_1\) escala \(\mathbf{i}\) ao longo do eixo \(x\), \(v_2\) escala \(\mathbf{j}\) ao longo do eixo \(y\), e \(v_3\) escala \(\mathbf{k}\) ao longo do eixo \(z\). A soma desses três vetores da base escalonados reconstrói \(\mathbf{v}\) exatamente. Por exemplo, o vetor \((3, -1, 2)\) é escrito como \(3\,\mathbf{i} - \mathbf{j} + 2\,\mathbf{k}\), significando um deslocamento de três unidades na direção \(x\), uma unidade na direção negativa de \(y\) e duas unidades na direção \(z\). Essa representação torna explícita a decomposição de \(\mathbf{v}\) em contribuições ao longo de cada direção coordenada.

## Operações com vetores

As operações algébricas básicas com vetores são a adição, a subtração e a multiplicação por escalar. Essas operações são definidas componente a componente e admitem interpretações geométricas claras. Dados dois vetores \(\mathbf{u} = (u_1, u_2, u_3)\) e \(\mathbf{v} = (v_1, v_2, v_3)\) em \(\mathbb{R}^3\), sua soma é definida como segue.

\[
\mathbf{u} + \mathbf{v} = (u_1+v_1,\; u_2+v_2,\; u_3+v_3)
\]

Geometricamente, a adição de vetores corresponde a colocar o ponto inicial de \(\mathbf{v}\) no ponto terminal de \(\mathbf{u}\). O vetor resultante conecta o ponto inicial de \(\mathbf{u}\) ao ponto terminal de \(\mathbf{v}\). Essa construção é conhecida como regra do triângulo.

Uma formulação equivalente, a regra do paralelogramo, coloca ambos os vetores em um ponto inicial comum e identifica sua soma com a diagonal do paralelogramo que eles determinam.

A multiplicação por escalar por um número real \(\lambda \in \mathbb{R}\) escala cada componente uniformemente.

\[
\lambda\,\mathbf{v} = (\lambda v_1,\; \lambda v_2,\; \lambda v_3)
\]

Quando \(\lambda > 0\), o vetor resultante tem a mesma direção de \(\mathbf{v}\) e módulo escalonado por \(\lambda\). Quando \(\lambda < 0\), a direção é invertida. Quando \(\lambda = 0\), o resultado é o vetor nulo. A subtração é definida combinando as duas operações anteriores: \(\mathbf{u} - \mathbf{v} = \mathbf{u} + (-1)\mathbf{v}\), o que resulta em \((u_1-v_1,\ u_2-v_2,\ u_3-v_3)\).

## Propriedades algébricas

As operações de adição de vetores e multiplicação por escalar satisfazem um conjunto de propriedades fundamentais que valem para todos os vetores \(\mathbf{u}, \mathbf{v}, \mathbf{w} \in \mathbb{R}^n\) e todos os escalares \(\lambda, \mu \in \mathbb{R}\).

+ A adição é comutativa, ou seja, \(\mathbf{u} + \mathbf{v} = \mathbf{v} + \mathbf{u}\), e associativa, de modo que \((\mathbf{u} + \mathbf{v}) + \mathbf{w} = \mathbf{u} + (\mathbf{v} + \mathbf{w}).\)

+ O vetor nulo \(\mathbf{0}\) atua como elemento neutro aditivo, satisfazendo \(\mathbf{v} + \mathbf{0} = \mathbf{v}\) para todo \(\mathbf{v}\), e cada vetor \(\mathbf{v}\) tem um inverso aditivo \(-\mathbf{v} = (-1)\mathbf{v}\) tal que \(\mathbf{v} + (-\mathbf{v}) = \mathbf{0}.\)

+ A multiplicação por escalar distribui-se sobre a adição de vetores de acordo com \(\lambda(\mathbf{u} + \mathbf{v}) = \lambda\mathbf{u} + \lambda\mathbf{v}\), e sobre a adição de escalares de acordo com \((\lambda + \mu)\mathbf{v} = \lambda\mathbf{v} + \mu\mathbf{v}\). A multiplicação por escalar é compatível com o produto de escalares: \((\lambda\mu)\mathbf{v} = \lambda(\mu\mathbf{v})\), e o escalar 1 atua como elemento neutro multiplicativo, com \(1 \cdot \mathbf{v} = \mathbf{v}.\)

> Essas propriedades não são incidentais: juntas, elas constituem os axiomas que definem um espaço vetorial. O conjunto \(\mathbb{R}^n\) equipado com essas duas operações forma um espaço vetorial sobre o corpo \(\mathbb{R}\), uma estrutura que será examinada com maior generalidade no verbete sobre espaços vetoriais.

## Norma de um vetor

A norma, ou módulo, de um vetor \(\mathbf{v} = (v_1, v_2, v_3)\) é um número real não negativo que mede seu comprimento. Ela é definida pela seguinte expressão:

\[
\|\mathbf{v}\| = \sqrt{v_1^2 + v_2^2 + v_3^2}
\]

Essa fórmula é uma consequência direta do teorema de Pitágoras aplicado iterativamente ao longo dos eixos coordenados. Em \(\mathbb{R}^2\), a fórmula análoga é:

\[\|\mathbf{v}\| = \sqrt{v_1^2 + v_2^2}\]

Como exemplo, considere o vetor \(\mathbf{v} = (2, -3, 6)\) em \(\mathbb{R}^3\). Sua norma é calculada somando os quadrados de suas componentes e extraindo a raiz quadrada:

\[
\begin{align}
\|\mathbf{v}\| &= \sqrt{2^2+(-3)^2+6^2} \\[6pt]
               &= \sqrt{4+9+36} \\[6pt]
               &= \sqrt{49} \\[6pt]
               &= 7
\end{align}
\]

Cada termo sob o radical corresponde à contribuição quadrática de uma direção coordenada, e o resultado confirma que \(\mathbf{v}\) tem comprimento 7. Um vetor cuja norma é igual a um é chamado de vetor unitário. Dado qualquer vetor não nulo \(\mathbf{v}\), é sempre possível construir um vetor unitário apontando na mesma direção dividindo \(\mathbf{v}\) por sua norma. Essa operação é chamada de normalização.

\[
\hat{\mathbf{v}} = \frac{\mathbf{v}}{\|\mathbf{v}\|}
\]

O vetor resultante \(\hat{\mathbf{v}}\) satisfaz \(\|\hat{\mathbf{v}}\| = 1\) por construção.

## Produto escalar

O produto escalar, também chamado de produto interno, é uma operação binária que toma dois vetores e retorna um número real. Para \(\mathbf{u}, \mathbf{v} \in \mathbb{R}^n\), ele é definido algebricamente como a soma dos produtos das componentes correspondentes.

\[
\mathbf{u} \cdot \mathbf{v} = \sum_{i=1}^{n} u_i\, v_i = u_1 v_1 + u_2 v_2 + \cdots + u_n v_n
\]

O produto escalar admite uma formulação geométrica equivalente em termos do ângulo \(\theta\) entre os dois vetores.

\[
\mathbf{u} \cdot \mathbf{v} = \|\mathbf{u}\| \,\|\mathbf{v}\|\cos\theta
\]

O fator \(\cos\theta\) conecta o produto escalar ao cosseno do ângulo entre os dois vetores, e é precisamente essa relação que torna o produto escalar uma ferramenta poderosa para medir alinhamento e ortogonalidade. Quando \(\mathbf{u} \cdot \mathbf{v} = 0\) e nenhum dos vetores é nulo, segue que \(\cos\theta = 0\), logo \(\theta = \pi/2\). Dois vetores que satisfazem essa condição são ditos ortogonais. Reciprocamente, quando os vetores são paralelos, \(\theta = 0\) ou \(\theta = \pi\), e o produto escalar é igual a \(\pm\|\mathbf{u}\|\,\|\mathbf{v}\|\). O produto escalar também fornece uma expressão direta para a norma: \(\|\mathbf{v}\|^2 = \mathbf{v} \cdot \mathbf{v}\). Como aplicação, considere \(\mathbf{u} = (1, 2, -1)\) e \(\mathbf{v} = (3, 0, 3)\). O produto escalar é calculado como segue.

\[
\begin{align}
\mathbf{u} \cdot \mathbf{v} &= (1)(3)+(2)(0)+(-1)(3) \\[6pt]
                             &= 3+0-3 \\[6pt]
                             &= 0
\end{align}
\]

Como o resultado é zero, os dois vetores são ortogonais. Essa conclusão pode ser verificada geometricamente observando que nenhum dos vetores é um múltiplo escalar do outro e que suas componentes satisfazem exatamente a condição de ortogonalidade.

## Produto vetorial

O produto vetorial é uma operação definida para vetores em \(\mathbb{R}^3\) que toma dois vetores e retorna um terceiro vetor. Diferentemente do produto escalar, o resultado não é um escalar, mas um vetor, e por essa razão a operação também é chamada de produto vetorial. Dados \(\mathbf{u} = (u_1, u_2, u_3)\) e \(\mathbf{v} = (v_1, v_2, v_3)\), seu produto vetorial é definido pela seguinte fórmula, expressa como o determinante de uma matriz.

\[
\mathbf{u} \times \mathbf{v} =
\begin{vmatrix}
\mathbf{i} & \mathbf{j} & \mathbf{k} \\[6pt]
u_1 & u_2 & u_3 \\[6pt]
v_1 & v_2 & v_3
\end{vmatrix}
\]

Expandindo ao longo da primeira linha, obtém-se a forma explícita em componentes.

\[
\mathbf{u} \times \mathbf{v} = (u_2 v_3 - u_3 v_2,\; u_3 v_1 - u_1 v_3,\; u_1 v_2 - u_2 v_1)
\]

O vetor resultante é ortogonal tanto a \(\mathbf{u}\) quanto a \(\mathbf{v}\), como pode ser verificado calculando os produtos escalares \((\mathbf{u} \times \mathbf{v}) \cdot \mathbf{u}\) e \((\mathbf{u} \times \mathbf{v}) \cdot \mathbf{v}\), ambos iguais a zero. A direção de \(\mathbf{u} \times \mathbf{v}\) é determinada pela regra da mão direita: se os dedos da mão direita se curvam de \(\mathbf{u}\) em direção a \(\mathbf{v}\), o polegar aponta na direção de \(\mathbf{u} \times \mathbf{v}\). O módulo do produto vetorial tem uma interpretação geométrica natural:
\[
\|\mathbf{u} \times \mathbf{v}\| = \|\mathbf{u}\|\,\|\mathbf{v}\|\sin\theta
\]

Essa quantidade é igual à área do paralelogramo gerado por \(\mathbf{u}\) e \(\mathbf{v}\). Em particular, \(\mathbf{u} \times \mathbf{v} = \mathbf{0}\) se e somente se \(\sin\theta = 0\), isto é, se e somente se os vetores são paralelos. O produto vetorial é anticomutativo: \(\mathbf{v} \times \mathbf{u} = -(\mathbf{u} \times \mathbf{v})\), o que reflete a inversão de orientação quando a ordem dos operandos é trocada.


Como exemplo concreto, considere \(\mathbf{u} = (1, 2, 3)\) e \(\mathbf{v} = (4, 5, 6)\). Aplicando a fórmula em componentes, obtém-se o seguinte.
\[
\begin{align}
\mathbf{u} \times \mathbf{v} &= (u_2v_3-u_3v_2,\; u_3v_1-u_1v_3,\; u_1v_2-u_2v_1) \\[6pt]
&= (2\cdot6-3\cdot5,\; 3\cdot4-1\cdot6,\; 1\cdot5-2\cdot4) \\[6pt]
&= (12-15,\; 12-6,\; 5-8) \\[6pt]
&= (-3,\; 6,\; -3)
\end{align}
\]
Pode-se verificar que o resultado é ortogonal tanto a \(\mathbf{u}\) quanto a \(\mathbf{v}\) calculando os dois produtos escalares. Para o primeiro:
\[
(-3,\;6,\;-3)\cdot(1,\;2,\;3) = - 3 + 12 - 9 = 0
\]
e para o segundo:

\[
(-3,\;6,\;-3)\cdot(4,\;5,\;6) = - 12 + 30 - 18 = 0
\]

Ambos os resultados são zero, confirmando que \(\mathbf{u} \times \mathbf{v}\) é perpendicular a ambos os fatores.
