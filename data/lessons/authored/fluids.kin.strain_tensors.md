# Tensores de deformação finita e infinitesimal

As medidas de deformação indicam o quanto uma deformação altera distâncias e ângulos em relação a uma configuração de referência, independentemente de rotações rígidas. O tensor de deformação infinitesimal lineariza o gradiente simétrico de deslocamento para pequenas deformações, enquanto o tensor de deformação finita de Green-Lagrange permanece exato para alongamentos arbitrários. As deformações principais diagonalizam o tensor de deformação e fornecem os alongamentos extremos ao longo das direções materiais.

## Deformação infinitesimal e cisalhamento de engenharia

Para um campo de deslocamento pequeno $\mathbf{u}(\mathbf{x})$, o tensor de deformação infinitesimal é $\varepsilon_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$. Para um deslocamento plano linear $u_x = ax + by$ e $u_y = cx + dy$ com $a = 0,05$, $b = 0,02$, $c = -0,01$ e $d = 0,03$, a deformação fora da diagonal é $\varepsilon_{xy} = (b+c)/2 = 0,005$. A deformação de cisalhamento de engenharia é o dobro da componente do tensor, $\gamma_{xy} = 0,01$. As partes antissimétricas do gradiente de deslocamento são rotações rígidas, não deformações.

## Deformação finita de Green-Lagrange

Quando os gradientes não são pequenos, a variação do comprimento ao quadrado usa o tensor de Green-Lagrange $\mathbf{E} = \frac{1}{2}(\mathbf{F}^T\mathbf{F} - \mathbf{I})$. Em uma dimensão com $x(X) = (1+s)X + aX^2$, o gradiente de deformação é $F = dx/dX = 1 + s + 2aX$ e $E = (F^2 - 1)/2$. Para $s = 0,10$, $a = 0,05\text{ m}^{-1}$ e $X = 2\text{ m}$, $F = 1,1 + 0,2 = 1,3$ e $E = (1,3^2 - 1)/2 = 0,345$. A deformação linear $s + 2aX$ daria 0,30 e perderia a correção quadrática para esse alongamento grande.

## Deformações principais e invariantes

As deformações principais são os autovalores do tensor de deformação simétrico; ao longo dessas direções a componente de cisalhamento se anula. Para $\varepsilon = [[0,02, 0,01], [0,01, -0,01]]$, os autovalores são
$$\varepsilon_{1,2} = \frac{a+b}{2} \pm \sqrt{\left(\frac{a-b}{2}\right)^2 + c^2} = 0,005 \pm \sqrt{0,015^2 + 0,01^2} = 0,0230,\; -0,0130.$$
A deformação principal máxima é 0,0230. Seu traço $a+b = 0,01$ é igual à soma das deformações principais e mede a deformação volumétrica em pequenas deformações.

## Definições e equações governantes

Seja $\mathbf{u} = \mathbf{x} - \mathbf{X}$ o deslocamento. O tensor de deformação infinitesimal é $\boldsymbol{\varepsilon} = \frac{1}{2}(\nabla\mathbf{u} + \nabla\mathbf{u}^T)$ com componentes $\varepsilon_{ij} = \frac{1}{2}(\partial_j u_i + \partial_i u_j)$. Ele supõe $|\nabla\mathbf{u}| \ll 1$. O tensor finito de Green-Lagrange é $\mathbf{E} = \frac{1}{2}(\mathbf{F}^T\mathbf{F} - \mathbf{I})$ com $\mathbf{F} = \mathbf{I} + \nabla\mathbf{u}$, que para gradientes pequenos se expande em $\boldsymbol{\varepsilon}$ mais termos quadráticos. Em três dimensões, a deformação volumétrica é $\varepsilon_{kk} = \operatorname{tr}\boldsymbol{\varepsilon} = \Delta V/V_0$ em primeira ordem. Para um tensor simétrico bidimensional $[[a,c],[c,b]]$, os autovalores resolvem $\lambda^2 - (a+b)\lambda + (ab - c^2) = 0$, fornecendo a fórmula das deformações principais usada acima.

## Dedução

Expanda o comprimento ao quadrado atual de uma linha material: $|d\mathbf{x}|^2 - |d\mathbf{X}|^2 = d\mathbf{X}^T(\mathbf{F}^T\mathbf{F} - \mathbf{I})d\mathbf{X} = 2\,d\mathbf{X}^T\mathbf{E}\,d\mathbf{X}$. Definindo $\mathbf{F} = \mathbf{I} + \nabla\mathbf{u}$ e descartando os termos quadráticos no gradiente de deslocamento, resta $d\mathbf{X}^T(\nabla\mathbf{u} + \nabla\mathbf{u}^T)d\mathbf{X} = 2\,d\mathbf{X}^T\boldsymbol{\varepsilon}\,d\mathbf{X}$. O tensor antissimétrico de rotação desaparece porque contribui com uma forma quadrática puramente antissimétrica. Diagonalizar a matriz simétrica $\boldsymbol{\varepsilon}$ por uma rotação ortogonal elimina o cisalhamento fora da diagonal e fornece os valores principais; a invariância do traço e do determinante decorre da semelhança da matriz.

## Exemplo resolvido

Uma barra unidimensional se deforma como $x(X) = 1,10X + 0,05X^2$ com $x$ e $X$ em m. Em $X = 2\text{ m}$, calcule $F$, $E$ e a deformação principal máxima do estado plano $\varepsilon = [[0,02, 0,01], [0,01, -0,01]]$.
1. Gradiente de deformação: $F = 1,10 + 2(0,05)(2) = 1,30$.
2. Deformação de Green-Lagrange: $E = (1,30^2 - 1)/2 = 0,69/2 = 0,345$, adimensional.
3. Deformação principal: média $= 0,005$, raio $= \sqrt{0,015^2 + 0,01^2} = 0,0180$, logo $\varepsilon_{max} = 0,0230$.
A aproximação linear do Passo 2 seria $1,30 - 1 = 0,30$, uma subestimação de 13 por cento porque a deformação é finita.

## Contraexemplo

O campo de deslocamento $u_x = -\omega y$, $u_y = \omega x$ tem $b = -\omega$ e $c = \omega$, portanto $\varepsilon_{xy} = (b+c)/2 = 0$. Embora todo ponto se mova, o material sofre apenas rotação rígida com deformação nula. Aplicar a fórmula de deformação linear cegamente a uma pequena deformação ainda recupera esse cancelamento; uma rotação finita, no entanto, produz gradientes de deslocamento não nulos, mas não deve receber deformação de Green-Lagrange não nula porque $\mathbf{F}^T\mathbf{F} = \mathbf{I}$.

## Erro comum

Confundir a deformação de cisalhamento do tensor $\varepsilon_{xy}$ com a deformação de cisalhamento de engenharia $\gamma_{xy} = 2\varepsilon_{xy}$ causa erros de fator dois nas relações tensão-deformação. Outro erro comum é usar a aproximação de pequenas deformações quando as deformações são grandes; o alongamento de um cabo ou a extensão de um polímero pode ser de dezenas de por cento e o termo quadrático em $E$ passa a importar.

## Conceitos relacionados

Esta aula se baseia em Gradiente de deformação e variação de volume pelo jacobiano e em Multiplicação de matrizes. Ela fornece a base para o tensor de taxa de deformação e para as condições de compatibilidade de deformação de Saint-Venant.
