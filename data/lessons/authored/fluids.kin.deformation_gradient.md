# Gradiente de deformação e variação de volume pelo jacobiano

Um corpo material se deforma de modo que pontos próximos se movem uns em relação aos outros. O gradiente de deformação $\mathbf{F} = \partial\mathbf{x}/\partial\mathbf{X}$ registra a aplicação linear local que leva vetores de referência a vetores atuais. Seu determinante é o jacobiano $J$, que fornece a razão de volume local e deve permanecer positivo para uma deformação admissível. O alongamento e o tensor de Cauchy-Green decorrem diretamente de $\mathbf{F}$.

## Alongamento de uma linha material sob um gradiente de deformação

Uma linha material infinitesimal $d\mathbf{X}$ torna-se $d\mathbf{x} = \mathbf{F}\,d\mathbf{X}$. Para uma direção inicial unitária $\mathbf{n}$, o alongamento é $\lambda = |\mathbf{F}\mathbf{n}|$. Com $\mathbf{F} = [[2, 0.5], [0, 1.5]]$ e uma direção a $30^\circ$ do eixo x, $\mathbf{F}\mathbf{n}$ tem componentes $2\cos 30^\circ + 0.5\sin 30^\circ$ e $1.5\sin 30^\circ$, resultando em um alongamento de 2,119. O alongamento é uma razão de comprimentos, portanto é adimensional e positivo.

## Determinante jacobiano e razão de volume

Em duas dimensões, o determinante jacobiano de $\mathbf{F} = [[a, b], [c, d]]$ é $J = ad - bc$; em três dimensões, é o determinante do produto triplo. Uma área de referência $dA_0$ é levada a $dA = J\,dA_0$ e, em três dimensões, $dV = J\,dV_0$. Para $\mathbf{F} = [[2, 0.3], [0.4, 1.5]]$, $J = 2(1.5) - 0.3(0.4) = 2.88$, de modo que a área ou o volume local se expande por 2,88. A admissibilidade material exige $J > 0$; um movimento isocórico (que preserva volume) tem $J = 1$ em todos os pontos.

## Tensor de Cauchy-Green e deformação finita

O tensor de Cauchy-Green à direita $\mathbf{C} = \mathbf{F}^T\mathbf{F}$ remove rotações rígidas da deformação e codifica os alongamentos ao quadrado. Para $\mathbf{F} = [[2, 0.5], [0.25, 1.5]]$, a entrada fora da diagonal é $C_{12} = ab + cd = 2(0.5) + 0.25(1.5) = 1.375$. Os alongamentos principais são as raízes quadradas dos autovalores de $\mathbf{C}$, e $J = \sqrt{\det\mathbf{C}}$. Uma rotação rígida $\mathbf{F} = \mathbf{R}$ fornece $\mathbf{C} = \mathbf{I}$, confirmando que C mede a deformação e não a orientação.

## Definições e equações governantes

Seja $\mathbf{x}(\mathbf{X},t)$ um movimento suave da posição de referência $\mathbf{X}$ para a posição atual $\mathbf{x}$. O gradiente de deformação é $F_{iJ} = \partial x_i/\partial X_J$ com $J = \det\mathbf{F} > 0$ exigido para a preservação da orientação. Uma linha material $d\mathbf{X}$ é levada a $d\mathbf{x} = \mathbf{F}d\mathbf{X}$. Os vetores de área material se transformam pela fórmula de Nanson $d\mathbf{a} = J\mathbf{F}^{-T}d\mathbf{A}$ e os elementos de volume por $dV = J\,dV_0$. A decomposição polar $\mathbf{F} = \mathbf{R}\mathbf{U}$ separa uma deformação em uma rotação $\mathbf{R}$ e um tensor de alongamento simétrico $\mathbf{U}$; o tensor de Cauchy-Green à direita $\mathbf{C} = \mathbf{F}^T\mathbf{F} = \mathbf{U}^2$ é invariante sob multiplicação à esquerda por uma rotação.

## Dedução

Expanda $\mathbf{x}(\mathbf{X}+d\mathbf{X}) - \mathbf{x}(\mathbf{X})$ até a primeira ordem em $d\mathbf{X}$. O termo linear é $\mathbf{F}d\mathbf{X}$ e os termos de ordem superior se anulam no limite local. A área de um paralelogramo deformado gerado por $\mathbf{F}e_1$ e $\mathbf{F}e_2$ é $|\det\mathbf{F}|$ vezes a área de referência, o que prova a relação de volume pelo jacobiano em duas dimensões e se generaliza para a fórmula de Euler-Jacobi em três dimensões. Calcular $\mathbf{F}^T\mathbf{F}$ componente a componente fornece $C_{ij} = \sum_k F_{ki}F_{kj}$, de modo que a entrada fora da diagonal $C_{12}$ soma os produtos da primeira e da segunda colunas de $\mathbf{F}$. Para uma rotação, $\mathbf{R}^T\mathbf{R} = \mathbf{I}$ e $\det\mathbf{R} = 1$, de modo que tanto o alongamento quanto a variação de volume desaparecem.

## Exemplo resolvido

Uma deformação plana tem $\mathbf{F} = [[2, 0.3], [0.4, 1.5]]$. Encontre a imagem da linha material $d\mathbf{X} = (1, 0)^T$, a razão de volume $J$ e $C_{12}$ para a matriz companheira $\mathbf{F}' = [[2, 0.5], [0.25, 1.5]]$.
1. Imagem da linha: $\mathbf{F}(1,0)^T = (2, 0.4)^T$, de modo que o alongamento é $\sqrt{4 + 0.16} = 2.04$.
2. Jacobiano: $J = (2)(1.5) - (0.3)(0.4) = 3 - 0.12 = 2.88$, de modo que o volume local cresce por um fator 2,88.
3. Para $\mathbf{F}'$, $C_{12} = (2)(0.5) + (0.25)(1.5) = 1.375$.
Todos os resultados são adimensionais; $J > 0$ confirma que a deformação não dobra o material sobre si mesmo.

## Contraexemplo

Uma aplicação de cisalhamento puro $x = X + \gamma Y$, $y = Y$ tem $\mathbf{F} = [[1, \gamma], [0, 1]]$ e $J = 1$ para todo $\gamma$. Quem argumenta que qualquer cisalhamento deve alterar a área é refutado por essa deformação: a área é preservada enquanto os alongamentos de linha e os ângulos mudam. Por outro lado, $\mathbf{F} = [[1, 0], [0, -1]]$ tem $J = -1$ e não é um movimento fisicamente admissível que preserva a orientação, pois reflete o material.

## Erro comum

Um erro frequente é identificar o gradiente de deformação com o tensor de deformação. $\mathbf{F}$ inclui rotação rígida, enquanto medidas de deformação como o tensor de Green-Lagrange $\mathbf{E} = (\mathbf{F}^T\mathbf{F} - \mathbf{I})/2$ se anulam para uma rotação pura. Outro erro é calcular o alongamento como as entradas diagonais de $\mathbf{F}$ sem projetar a matriz completa sobre a direção material.

## Conceitos relacionados

Esta aula se apoia nas descrições lagrangiana e euleriana do escoamento e em A matriz jacobiana e mudança de variáveis. Ela fornece a base para os tensores de deformação finita e infinitesimal e para o tensor taxa de deformação.
