# Equilíbrio hidrostático e empuxo

Um fluido em repouso não pode suportar tensão de cisalhamento, então seu tensor de tensões é uma pressão isotrópica e a equação do movimento se reduz a um equilíbrio entre o gradiente de pressão e a gravidade. A pressão aumenta linearmente com a profundidade em um líquido de densidade uniforme. Integrar a pressão sobre uma superfície submersa produz a força de empuxo, que, pelo princípio de Arquimedes, é igual ao peso do fluido deslocado e atua através do centroide do volume deslocado.

## Pressão hidrostática com a profundidade

Para um fluido incompressível estático de densidade $\rho$ sob gravidade $g$, $dp/dz = -\rho g$ com z para cima. À profundidade $h$ abaixo de uma superfície livre à pressão $p_0$, $p = p_0 + \rho g h$. Com pressão na superfície $101,3\text{ kPa}$, densidade $1000\text{ kg/m}^3$, profundidade $5\text{ m}$ e $g = 9,81\text{ m/s}^2$,
$$p = 101,3\text{ kPa} + \frac{1000 \times 9,81 \times 5}{1000}\text{ kPa} = 101,3 + 49,05 = 150,35\text{ kPa}.$$
A pressão depende apenas da profundidade em um fluido estático conexo de densidade constante; a forma do recipiente não importa, o que constitui o paradoxo hidrostático.

## Força de empuxo e volume deslocado

O princípio de Arquimedes afirma que a força de empuxo sobre um corpo submerso é igual ao peso do fluido deslocado: $F_b = \rho_f g V_{\mathrm{sub}}$. Para um bloco retangular de dimensões $0,2\text{ m}$, $0,3\text{ m}$ e $0,5\text{ m}$ com metade de seu volume submerso em água de densidade $1000\text{ kg/m}^3$, o volume deslocado é $V_{\mathrm{sub}} = 0,5(0,2)(0,3)(0,5) = 0,015\text{ m}^3$. Logo
$$F_b = 1000 \times 9,81 \times 0,015 = 147,15\text{ N}.$$
O empuxo atua para cima através do centroide do volume de fluido deslocado, não necessariamente através do centro de massa do próprio corpo.

## Equilíbrio de flutuação e profundidade submersa

Um corpo flutuando livremente desloca exatamente seu próprio peso: $\rho_b g V_b = \rho_f g V_{\mathrm{sub}}$. Para um prisma vertical de altura $h$ e área de seção transversal $A$ flutuando na vertical, $V_b = Ah$ e $V_{\mathrm{sub}} = Ah_{\mathrm{sub}}$, então a profundidade submersa é
$$h_{\mathrm{sub}} = h\frac{\rho_b}{\rho_f}.$$
Com $h = 10\text{ cm}$, densidade do corpo $600\text{ kg/m}^3$ e densidade do fluido $1000\text{ kg/m}^3$, $h_{\mathrm{sub}} = 10(0,6) = 6,00\text{ cm}$. A estabilidade contra tombamento também exige que a altura metacêntrica seja positiva, o que depende da forma e do centro de gravidade, não apenas da razão de densidades.

## Definições e equações governantes

Para um fluido estático, a velocidade é nula e o tensor de tensões de Cauchy não tem cisalhamento, então $\sigma_{ij} = -p\delta_{ij}$. A equação do movimento $0 = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{g}$ torna-se $-\nabla p + \rho\mathbf{g} = 0$. Com gravidade $\mathbf{g} = -g\hat{\mathbf{k}}$ e densidade constante, $\partial p/\partial x = \partial p/\partial y = 0$ e $dp/dz = -\rho g$; a integração dá $p(z) = p_0 - \rho g z$, ou $p = p_0 + \rho g h$ à profundidade $h$ abaixo de uma superfície de referência. Para um corpo submerso, a força resultante da pressão é $\mathbf{F}_b = -\oint_{\partial V}p\mathbf{n}\,dA$. Usando o teorema da divergência e $\nabla p = \rho_f\mathbf{g}$, isso é igual a $-\int_V \rho_f\mathbf{g}\,dV = -\rho_f\mathbf{g}V$, uma força para cima de módulo $\rho_f g V$ igual ao peso do fluido deslocado. Sua linha de ação passa pelo centroide do volume deslocado, o centro de empuxo. O equilíbrio de flutuação equilibra essa força para cima com o peso do corpo $\rho_b g V_b$.

## Dedução

Comece com o equilíbrio hidrostático $0 = -\nabla p + \rho\mathbf{g}$. Tomando o eixo z para cima, a equação vetorial tem uma componente não trivial $dp/dz = -\rho g$. Separando as variáveis e integrando de um nível de referência $z_0$ onde a pressão é $p_0$ até a profundidade $z = z_0 - h$, obtém-se $p = p_0 + \rho g h$. Para um corpo de volume $V$ totalmente submerso, decomponha a integral de superfície em forças de pressão; o teorema da divergência converte $\oint p\mathbf{n}\,dA$ em $\int\nabla p\,dV = \rho_f\mathbf{g}V$. A força sobre o corpo é oposta à pressão da normal externa, então aponta para cima com módulo $\rho_f gV$ e atua no centroide de $V$ porque o gradiente de pressão é uniforme. Para submersão parcial, aplique o mesmo argumento apenas ao volume deslocado $V_{\mathrm{sub}}$ abaixo da superfície livre. O equilíbrio de flutuação estabelece $\rho_b g V_b = \rho_f g V_{\mathrm{sub}}$, o que dá a fração submersa $V_{\mathrm{sub}}/V_b = \rho_b/\rho_f$.

## Exemplo resolvido

Água de densidade $1000\text{ kg/m}^3$ está sob pressão de superfície de $101,3\text{ kPa}$. Encontre a pressão à profundidade de $5\text{ m}$, depois a força de empuxo sobre um bloco $0,2\text{ m} \times 0,3\text{ m} \times 0,5\text{ m}$ com metade submersa em água, e a profundidade submersa de um prisma de $10\text{ cm}$ com densidade $600\text{ kg/m}^3$ na água.
1. Pressão hidrostática: $p = 101,3 + (1000)(9,81)(5)/1000 = 150,35\text{ kPa}$.
2. Volume deslocado: $0,5(0,2)(0,3)(0,5) = 0,015\text{ m}^3$.
3. Força de empuxo: $F_b = 1000 \times 9,81 \times 0,015 = 147,15\text{ N}$.
4. Profundidade de flutuação: $h_{\mathrm{sub}} = 10 \times 600/1000 = 6,00\text{ cm}$.
Os três resultados usam o equilíbrio estático; a força de empuxo no Passo 3 é igual ao peso da água deslocada.

## Contraexemplo

Um estudante coloca um bloco de densidade $800\text{ kg/m}^3$ na água e prevê que ele afunda porque o bloco pesa mais do que um litro de ar. O fluido deslocado relevante é a água, não o ar; o bloco flutua com $80\%$ de seu volume submerso porque $800/1000 = 0,8$. Um segundo contraexemplo é um balão de hélio no ar: ele sobe mesmo que o gás em seu interior tenha massa, porque o peso do ar deslocado excede o peso do balão. O empuxo depende da densidade do fluido deslocado e do volume deslocado, não apenas do peso do próprio corpo.

## Erro comum

Esquecer de converter de pressão manométrica para absoluta adiciona ou omite o termo atmosférico de $101,3\text{ kPa}$ quando o problema pede a pressão absoluta. Outro erro comum é usar o volume do corpo em vez do volume submerso em $F_b = \rho_f g V_{\mathrm{sub}}$, o que superestima o empuxo para um corpo flutuante. Por fim, tratar a densidade em kg/L como kg/m³ sem um fator de 1000 desloca toda pressão hidrostática em três ordens de grandeza.

## Conceitos relacionados

Esta aula se baseia na equação do movimento de Cauchy e na segunda lei de Newton. Ela fornece a base para escoamentos movidos por empuxo, medição de pressão e a equação de Young-Laplace para interfaces curvas.
