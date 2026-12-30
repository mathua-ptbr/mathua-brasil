# Condições de compatibilidade de deformações de Saint-Venant

Um campo de deformações não pode ser prescrito de forma arbitrária: ele deve provir de um campo de deslocamentos contínuo e unívoco, ao menos em um corpo simplesmente conexo. As equações de compatibilidade de Saint-Venant são restrições diferenciais que as seis componentes independentes de deformação de um campo tridimensional de pequenas deformações devem satisfazer para que os deslocamentos possam ser integrados a partir das deformações. Em problemas planos, elas se reduzem a uma única equação de compatibilidade. A compatibilidade é distinta do equilíbrio; ambas devem valer em um problema de valor de contorno elástico.

## Resíduo de compatibilidade de Saint-Venant em duas dimensões

Para um campo plano de deformações infinitesimais, a compatibilidade exige
$$\frac{\partial^2\varepsilon_{xx}}{\partial y^2} + \frac{\partial^2\varepsilon_{yy}}{\partial x^2} = 2\frac{\partial^2\varepsilon_{xy}}{\partial x\partial y}.$$
Para o campo polinomial $\varepsilon_{xx} = ay^2$, $\varepsilon_{yy} = bx^2$ e $\varepsilon_{xy} = cxy$, o resíduo é $2a + 2b - 2c$. Com $a = 0,2\text{ m}^{-2}$, $b = 0,1\text{ m}^{-2}$ e $c = 0,4\text{ m}^{-2}$, o resíduo é $0,4 + 0,2 - 0,8 = -0,2\text{ m}^{-2}$. Um resíduo não nulo prova que o campo de deformações não pode ser integrado a um deslocamento unívoco em um domínio simplesmente conexo.

## Deformação axissimétrica e compatibilidade

Para um deslocamento radial axissimétrico $u_r(r)$, as deformações radial e circunferencial são $\varepsilon_{rr} = du_r/dr$ e $\varepsilon_{\theta\theta} = u_r/r$. Derivando a relação da deformação circunferencial, obtém-se a identidade de compatibilidade axissimétrica
$$\frac{d(r\varepsilon_{\theta\theta})}{dr} = \varepsilon_{rr}.$$
Para $u_r = ar + b/r$ com $a = 0,05$ e $b = 2\text{ m}^2$, $\varepsilon_{\theta\theta} = a + b/r^2$. Em $r = 2\text{ m}$, $\varepsilon_{\theta\theta} = 0,05 + 2/4 = 0,55$. O deslocamento é unívoco e suave longe de $r = 0$; o termo $b/r$ daria uma deformação circunferencial infinita na origem, de modo que o domínio deve excluir o eixo se $b$ for não nulo.

## Campo de deformações a partir de um deslocamento compatível

Dado um campo de deslocamentos, as deformações seguem por derivação. Para $u_x = axy^2$ e $u_y = bx^2y$ com $a = 0,1\text{ m}^{-2}$ e $b = 0,2\text{ m}^{-2}$, $\partial_y u_x = 2axy$, $\partial_x u_y = 2bxy$ e $\varepsilon_{xx} = ay^2$, $\varepsilon_{yy} = bx^2$. A deformação de cisalhamento de engenharia é
$$\gamma_{xy} = \partial_y u_x + \partial_x u_y = 2(a+b)xy.$$
Em $x = 2\text{ m}$ e $y = 3\text{ m}$, $\gamma_{xy} = 2(0,3)(2)(3) = 3,60$. Como essas deformações provêm de um deslocamento unívoco, elas satisfazem automaticamente a compatibilidade de Saint-Venant; a equação de compatibilidade é uma identidade quando as deformações são construídas a partir de deslocamentos.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x})$ um campo de pequenos deslocamentos e $\varepsilon_{ij} = \frac{1}{2}(\partial_i u_j + \partial_j u_i)$ seu tensor de deformações infinitesimais. Dado um campo de deformações, recuperar $\mathbf{u}$ exige integrar seis expressões de componentes, o que impõe condições de integrabilidade. Eliminando as três componentes de deslocamento das seis componentes de deformação, obtêm-se as equações de compatibilidade de Saint-Venant $\varepsilon_{ij,kl} + \varepsilon_{kl,ij} - \varepsilon_{ik,jl} - \varepsilon_{jl,ik} = 0$ com as simetrias de índices apropriadas. No caso plano, a única condição independente é $\varepsilon_{xx,yy} + \varepsilon_{yy,xx} = 2\varepsilon_{xy,xy}$. Um campo de deformações compatível em um domínio simplesmente conexo determina $\mathbf{u}$ a menos de um movimento de corpo rígido infinitesimal (translação e rotação). Em um domínio multiplamente conexo, podem ser necessárias condições integrais adicionais em torno dos furos. Em termos da função de tensão de Airy, a compatibilidade combinada com a lei de Hooke isotrópica fornece a equação biharmônica para o campo de tensões na ausência de forças de corpo.

## Dedução

Para um campo plano de deslocamentos, $\varepsilon_{xx} = u_{x,x}$, $\varepsilon_{yy} = u_{y,y}$ e $2\varepsilon_{xy} = u_{x,y} + u_{y,x}$. Derive $\varepsilon_{xx}$ duas vezes em relação a y e $\varepsilon_{yy}$ duas vezes em relação a x: $\varepsilon_{xx,yy} = u_{x,xyy}$ e $\varepsilon_{yy,xx} = u_{y,yxx}$. Some-as para obter $\partial_{xy}(u_{x,y} + u_{y,x}) = 2\varepsilon_{xy,xy}$, pois as derivadas parciais mistas comutam para deslocamentos suaves. Isso prova a necessidade da condição de compatibilidade plana. Para o exemplo polinomial, a derivação fornece $2a + 2b - 2c$; se isso se anula identicamente, o campo de deformações é compatível e pode-se integrar $u_{x,x} = ay^2$ para obter $u_x = ay^2x + f(y)$, depois usar $u_{y,y} = bx^2$ e a relação de cisalhamento para determinar $f$ e o deslocamento em y. Para o deslocamento axissimétrico, a derivação direta de $\varepsilon_{\theta\theta} = u_r/r$ e o uso de $\varepsilon_{rr} = du_r/dr$ fornecem $d(r\varepsilon_{\theta\theta})/dr = du_r/dr = \varepsilon_{rr}$.

## Exemplo resolvido

Um campo plano de deformações tem $\varepsilon_{xx} = 0,2y^2$, $\varepsilon_{yy} = 0,1x^2$ e $\varepsilon_{xy} = 0,4xy$ com todos os coeficientes em 1/m². Verifique a compatibilidade e calcule a deformação circunferencial para $u_r = 0,05r + 2/r$ em $r = 2\text{ m}$, além da deformação de cisalhamento de engenharia para $u_x = 0,1xy^2$, $u_y = 0,2x^2y$ em $(2,3)\text{ m}$.
1. Resíduo de compatibilidade: $\partial_{yy}\varepsilon_{xx} + \partial_{xx}\varepsilon_{yy} - 2\partial_{xy}\varepsilon_{xy} = 2(0,2) + 2(0,1) - 2(0,4) = -0,2\text{ m}^{-2}$. O campo é incompatível.
2. Deformação circunferencial axissimétrica: $\varepsilon_{\theta\theta} = 0,05 + 2/4 = 0,55$.
3. Cisalhamento de engenharia: $\gamma_{xy} = 2(0,1+0,2)(2)(3) = 3,60$.

## Contraexemplo

Suponha que um estudante atribua uma deformação de cisalhamento constante não nula $\varepsilon_{xy} = \text{const}$ e deformações normais nulas em toda parte. O resíduo de compatibilidade é zero, então isso é localmente compatível e corresponde a um deslocamento de cisalhamento uniforme $u_x = \gamma y$, $u_y = 0$ a menos de rotação. Mas se o estudante, em vez disso, prescrever $\varepsilon_{xx} = 0$, $\varepsilon_{yy} = 0$ e $\varepsilon_{xy} = xy$ de modo a violar a condição das derivadas mistas, o resíduo $2\partial_{xy}\varepsilon_{xy} = 2$ não pode se anular, e não existe deslocamento unívoco. A falha não é uma questão de condições de contorno insuficientes; o próprio campo é incompatível.

## Erro comum

Esquecer o fator dois entre a deformação de cisalhamento tensorial $\varepsilon_{xy}$ e a deformação de cisalhamento de engenharia $\gamma_{xy}$ altera o resíduo de compatibilidade por um fator dois e pode fazer um campo compatível parecer incompatível. Outro erro comum é supor que um campo de tensões em equilíbrio é automaticamente compatível; o equilíbrio determina como a tensão diverge, enquanto a compatibilidade restringe como a deformação pode variar, e ambas são necessárias em conjunto. Por fim, verificar a compatibilidade apenas em uma sub-região ignora condições integrais adicionais em torno dos furos em corpos multiplamente conexos.

## Conceitos relacionados

Esta aula se apoia em Tensores de deformação finita e infinitesimal e nas equações de Navier-Cauchy da elastodinâmica. Ela fornece a base para a função de tensão de Airy, os problemas de valor de contorno da elasticidade plana e a torção de Saint-Venant.
