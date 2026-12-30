# Tensões principais e invariantes de tensão

Um tensor de tensões depende da orientação dos eixos coordenados usados para descrevê-lo, mas o estado físico em um ponto não depende. Girar os eixos pode eliminar todas as componentes de cisalhamento em três planos mutuamente perpendiculares. As tensões normais nesses planos são as tensões principais, os autovalores do tensor de tensões de Cauchy simétrico. Traço, determinante e um segundo invariante não mudam com a rotação e caracterizam o estado independentemente das coordenadas.

## Tensões principais em duas dimensões

Para um tensor de tensões planas simétrico $\boldsymbol{\sigma} = [[\sigma_{xx},\sigma_{xy}],[\sigma_{xy},\sigma_{yy}]]$, os autovalores resolvem $\det(\boldsymbol{\sigma}-\lambda\mathbf{I}) = 0$. Na forma fechada,
$$\lambda_{1,2} = \frac{\sigma_{xx}+\sigma_{yy}}{2} \pm \sqrt{\left(\frac{\sigma_{xx}-\sigma_{yy}}{2}\right)^2 + \sigma_{xy}^2}.$$
Para $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ e $\sigma_{xy} = 30\text{ MPa}$, a média é $50\text{ MPa}$ e o raio é $\sqrt{30^2+30^2} = 42,43\text{ MPa}$. A maior tensão principal é $\lambda_1 = 50 + 42,43 = 92,43\text{ MPa}$ e a menor é $7,57\text{ MPa}$.

## Invariantes de tensão e o determinante

O traço $I_1 = \sigma_{xx} + \sigma_{yy} + \sigma_{zz}$ e o determinante $I_3 = \det\boldsymbol{\sigma}$ são invariantes sob rotações ortogonais dos eixos coordenados. Em duas dimensões o segundo invariante é $I_2 = \det\boldsymbol{\sigma} = \sigma_{xx}\sigma_{yy} - \sigma_{xy}^2$. Para $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ e $\sigma_{xy} = 30\text{ MPa}$, $I_2 = (80)(20) - 30^2 = 1600 - 900 = 700\text{ MPa}^2$. Um determinante positivo para um tensor simétrico $2\times2$ significa que ambas as tensões principais têm o mesmo sinal; se o determinante for negativo, as tensões principais têm sinais opostos.

## Tensão de cisalhamento máxima e círculo de Mohr

A tensão de cisalhamento máxima no plano é metade da diferença das duas tensões principais no plano, o que é igual ao raio do círculo de Mohr:
$$\tau_{\max} = \sqrt{\left(\frac{\sigma_{xx}-\sigma_{yy}}{2}\right)^2 + \sigma_{xy}^2}.$$
Para o mesmo estado com $80\text{ MPa}$, $20\text{ MPa}$ e $30\text{ MPa}$, $\tau_{\max} = \sqrt{30^2 + 30^2} = 42,43\text{ MPa}$. Ela atua em planos girados $45^\circ$ em relação aos eixos principais. Em três dimensões a tensão de cisalhamento máxima absoluta é metade da maior diferença entre todas as três tensões principais, de modo que estudos de tensão plana devem verificar também a tensão principal nula fora do plano.

## Definições e equações governantes

Seja $\boldsymbol{\sigma}$ um tensor de tensões de Cauchy $3\times3$ real simétrico. Pelo teorema espectral, ele tem autovalores reais $\sigma_1,\sigma_2,\sigma_3$ e uma base ortonormal de autovetores. As direções principais $\mathbf{n}_k$ satisfazem $\boldsymbol{\sigma}\mathbf{n}_k = \sigma_k\mathbf{n}_k$, de modo que a tração em um plano principal é puramente normal, sem cisalhamento. A equação característica é $\lambda^3 - I_1\lambda^2 + I_2\lambda - I_3 = 0$, onde $I_1 = \operatorname{tr}\boldsymbol{\sigma}$, $I_2 = \frac{1}{2}[(\operatorname{tr}\boldsymbol{\sigma})^2 - \operatorname{tr}\boldsymbol{\sigma}^2]$ e $I_3 = \det\boldsymbol{\sigma}$. Em duas dimensões $I_2 = \det\boldsymbol{\sigma} = \sigma_{xx}\sigma_{yy} - \sigma_{xy}^2$. O módulo máximo de cisalhamento em qualquer plano é $\tau_{\max} = (\sigma_{\max} - \sigma_{\min})/2$, atingido em planos que bissectam as direções das tensões principais máxima e mínima. Em tensão plana uma tensão principal é nula, de modo que o raio no plano pode não ser o máximo absoluto se $\sigma_1$ e $\sigma_2$ tiverem o mesmo sinal.

## Dedução

Para uma matriz simétrica $2\times2$ $[[a,b],[b,c]]$, a equação característica é $\lambda^2 - (a+c)\lambda + (ac-b^2) = 0$. Seu discriminante é $(a+c)^2 - 4(ac-b^2) = (a-c)^2 + 4b^2 \ge 0$, de modo que sempre existem autovalores reais. Completar o quadrado dá $\lambda = (a+c)/2 \pm \sqrt{((a-c)/2)^2 + b^2}$, que é a fórmula do círculo de Mohr. O autovetor para $\lambda_1$ satisfaz $(a-\lambda_1)v_x + b v_y = 0$, dando o ângulo da direção principal $\tan 2\theta_p = 2b/(a-c)$. A tensão de cisalhamento em função do ângulo do plano $\theta$ é $\tau(\theta) = -(a-c)\sin(2\theta)/2 + b\cos(2\theta)$; seu módulo extremo é o raio, em $\tan 2\theta_s = -(a-c)/(2b)$, que difere de $45^\circ$ do ângulo principal $\theta_p$. Traço e determinante são invariantes porque são iguais a somas e produtos de autovalores, que não dependem da base usada para escrever a matriz.

## Exemplo resolvido

Um estado de tensão plana tem $\sigma_{xx} = 80\text{ MPa}$, $\sigma_{yy} = 20\text{ MPa}$ e $\sigma_{xy} = 30\text{ MPa}$. Encontre as tensões principais, o invariante determinante e a tensão de cisalhamento máxima no plano.
1. Tensão média: $(80 + 20)/2 = 50\text{ MPa}$.
2. Raio de Mohr: $\sqrt{((80-20)/2)^2 + 30^2} = \sqrt{30^2 + 30^2} = 42,43\text{ MPa}$.
3. Tensões principais: $\lambda_1 = 50 + 42,43 = 92,43\text{ MPa}$ e $\lambda_2 = 50 - 42,43 = 7,57\text{ MPa}$.
4. Determinante: $I_2 = (80)(20) - 30^2 = 700\text{ MPa}^2$.
5. Cisalhamento máximo no plano: $\tau_{\max} = 42,43\text{ MPa}$, em planos a $45^\circ$ dos eixos principais.

## Contraexemplo

Um estado de tensão hidrostática $\boldsymbol{\sigma} = -50\text{ MPa}\,\mathbf{I}$ tem componentes normais iguais e cisalhamento nulo. Seu círculo de Mohr colapsa em um ponto em $-50\text{ MPa}$ com raio zero, de modo que nenhum plano carrega tensão de cisalhamento, embora o tensor de tensões seja não nulo. Por outro lado, uma tração uniaxial $\sigma_{xx} = 100\text{ MPa}$ com todas as outras componentes nulas tem tensões principais $100, 0, 0\text{ MPa}$ e uma tensão de cisalhamento máxima não nula de $50\text{ MPa}$ em três dimensões, embora o bloco $2\times2$ no plano tenha raio zero. Ignorar a tensão principal nula fora do plano deixaria passar a tensão de cisalhamento máxima tridimensional.

## Erro comum

Um erro comum é chamar $\sigma_{xy}$ de tensão de cisalhamento máxima; a tensão de cisalhamento máxima real no plano é o raio do círculo de Mohr, que é sempre pelo menos $|\sigma_{xy}|$ e só é igual a ele quando $\sigma_{xx} = \sigma_{yy}$. Outro erro é subtrair as tensões principais sem dividir por dois, reportando a diferença das tensões principais como cisalhamento máximo. Por fim, tratar as raízes características como complexas para um tensor de tensões real simétrico é impossível; tensores não simétricos podem ter autovalores complexos, mas o tensor de tensões de Cauchy é simétrico.

## Conceitos relacionados

Esta aula se baseia em Balanço de momento angular e simetria das tensões e em Autovalores e diagonalização de matrizes simétricas. Ela fornece a base para critérios de escoamento, elasticidade em tensão plana e deformação plana e a função de tensão de Airy.
