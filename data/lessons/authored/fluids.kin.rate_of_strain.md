# Gradiente de velocidade, tensor taxa de deformação e tensor de rotação

A deformação de um fluido ocorre continuamente no tempo. O gradiente de velocidade $\mathbf{L} = \nabla\mathbf{u}$ com componentes $L_{ij} = \partial u_i/\partial x_j$ se decompõe em um tensor taxa de deformação simétrico $\mathbf{D} = (\mathbf{L} + \mathbf{L}^T)/2$, que altera comprimentos e ângulos, e um tensor de rotação antissimétrico $\mathbf{\Omega} = (\mathbf{L} - \mathbf{L}^T)/2$, que gira rigidamente os elementos de fluido. O traço de D é a taxa de dilatação volumétrica, e D determina a tensão viscosa newtoniana.

## Tensor taxa de deformação a partir do gradiente de velocidade

O tensor taxa de deformação tem componentes $D_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$ com unidades de segundos recíprocos. A componente de cisalhamento mede a taxa de variação do ângulo entre elementos de linha materiais. Para o gradiente de velocidade
$$\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1},$$
$D_{xy} = (L_{xy} + L_{yx})/2 = (2 - 0.5)/2 = 0.75\text{ s}^{-1}$. As entradas diagonais medem taxas de extensão ao longo dos eixos coordenados; sua soma $D_{xx} + D_{yy} = 0$ aqui confirma a preservação local de área em escoamento incompressível plano.

## Tensor de rotação e taxa de rotação local

O tensor de rotação é a parte antissimétrica $\Omega_{ij} = \frac{1}{2}(\partial u_i/\partial x_j - \partial u_j/\partial x_i)$. Para o mesmo gradiente de velocidade $\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1}$, $\Omega_{xy} = (2 - (-0.5))/2 = 1.25\text{ s}^{-1}$. Um elemento de fluido gira sem deformação a essa taxa enquanto sua forma muda de acordo com D. Em três dimensões, o vetor axial de $\mathbf{\Omega}$ é a metade da vorticidade, $\boldsymbol\omega/2$, de modo que escoamento irrotacional significa rotação nula em todos os pontos.

## Módulo da taxa de deformação e taxas principais

A norma de Frobenius $\sqrt{\mathbf{D}:\mathbf{D}} = \sqrt{D_{ij}D_{ij}}$ é uma medida de deformação invariante por rotação. Para um tensor taxa de deformação diagonal 3D $\mathbf{D} = \operatorname{diag}(0.3, -0.2, 0.1)\text{ s}^{-1}$, a soma dos quadrados é $0.09 + 0.04 + 0.01 = 0.14$, logo $\sqrt{\mathbf{D}:\mathbf{D}} = 0.374\text{ s}^{-1}$. Para escoamento incompressível $\operatorname{tr}\mathbf{D} = 0$, então as taxas principais somam zero e ao menos uma é positiva e uma é negativa, a menos que o escoamento não tenha deformação.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x},t)$ um campo de velocidade suave. O gradiente de velocidade tem componentes $L_{ij} = \partial u_i/\partial x_j$. Sua parte simétrica $D_{ij} = (L_{ij} + L_{ji})/2$ é o tensor taxa de deformação e sua parte antissimétrica $\Omega_{ij} = (L_{ij} - L_{ji})/2$ é o tensor de rotação. O traço $\operatorname{tr}\mathbf{D} = \partial u_i/\partial x_i = \nabla\cdot\mathbf{u}$ é a taxa de expansão volumétrica; a incompressibilidade impõe $\nabla\cdot\mathbf{u} = 0$. Para fluidos newtonianos incompressíveis, a tensão viscosa é $\tau_{ij} = 2\mu D_{ij}$, de modo que D é a peça constitutiva central. O tensor de rotação é antissimétrico com apenas três componentes independentes, reunidas no vetor axial $\boldsymbol{\omega} = \nabla\times\mathbf{u}$ por meio de $\Omega_{ij} = -\frac{1}{2}\epsilon_{ijk}\omega_k$, onde $\epsilon_{ijk}$ é o tensor alternado.

## Dedução

Tome dois pontos materiais vizinhos separados por $d\mathbf{x}$. Sua velocidade relativa é $d\mathbf{u} = \mathbf{L}\,d\mathbf{x}$. A taxa de variação do quadrado da separação é $d/dt|d\mathbf{x}|^2 = 2\,d\mathbf{x}^T\mathbf{L}\,d\mathbf{x} = d\mathbf{x}^T(\mathbf{L}+\mathbf{L}^T)d\mathbf{x} = 2\,d\mathbf{x}^T\mathbf{D}\,d\mathbf{x}$, pois a parte antissimétrica contribui com zero para a forma quadrática. Portanto, apenas a parte simétrica estica as linhas materiais. Um elemento de volume varia à taxa $\nabla\cdot\mathbf{u} = \operatorname{tr}\mathbf{D}$. A parte antissimétrica satisfaz $\Omega_{ij} + \Omega_{ji} = 0$ e representa uma rotação rígida infinitesimal; em duas dimensões, sua única componente independente é $\Omega_{xy} = (\partial u_x/\partial y - \partial u_y/\partial x)/2 = -\omega_z/2$.

## Exemplo resolvido

Um gradiente de velocidade plano é $\mathbf{L} = [[0, 2], [-0.5, 0]]\text{ s}^{-1}$. Encontre $\mathbf{D}$, $\mathbf{\Omega}$, a taxa de cisalhamento e a taxa de rotação.
1. Parte simétrica: $D_{xy} = (2 + (-0.5))/2 = 0.75\text{ s}^{-1}$, com $D_{xx} = D_{yy} = 0$.
2. Parte antissimétrica: $\Omega_{xy} = (2 - (-0.5))/2 = 1.25\text{ s}^{-1}$.
3. Vorticidade: $\omega_z = -2\Omega_{xy} = -2.50\text{ s}^{-1}$.
4. Norma para $\mathbf{D} = \operatorname{diag}(0.3, -0.2, 0.1)\text{ s}^{-1}$: $\sqrt{0.3^2 + (-0.2)^2 + 0.1^2} = 0.374\text{ s}^{-1}$.
O elemento gira no sentido horário à taxa de rotação enquanto se cisalha a 0,75 segundos recíprocos.

## Contraexemplo

Um campo de velocidade $u = -\Omega y$, $v = \Omega x$ tem $L_{xy} = -\Omega$ e $L_{yx} = \Omega$. Então $D_{xy} = 0$ e $\Omega_{xy} = -\Omega$, de modo que o elemento gira como um corpo rígido com taxa de deformação nula. Aplicar apenas a fórmula de cisalhamento $\partial u/\partial y$ atribuiria erroneamente uma taxa de deformação por cisalhamento não nula. Este contraexemplo mostra por que apenas a combinação simétrica entra em D.

## Erro comum

Um erro muito comum é chamar o gradiente de velocidade completo de tensor taxa de deformação. A parte antissimétrica não deforma os elementos materiais; apenas os gira. Outro erro é omitir o fator de um meio ao relacionar a rotação com a vorticidade, ou tratar a taxa de cisalhamento de engenharia $\partial u/\partial y + \partial v/\partial x$ como uma componente de tensor sem seu fator de um meio.

## Conceitos relacionados

Esta aula se baseia em Tensores de deformação finita e infinitesimal e Derivada material e aceleração convectiva. Ela fornece a base para vorticidade e escoamento irrotacional e para a modelagem constitutiva newtoniana.
