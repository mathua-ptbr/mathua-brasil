# Relações de salto de Rankine-Hugoniot e choques normais

Um choque normal é uma descontinuidade fina através da qual um escoamento supersônico desacelera para escoamento subsônico, com aumentos abruptos de pressão, densidade e temperatura. A conservação de massa, quantidade de movimento e energia através do choque fornece as relações de salto de Rankine-Hugoniot, que determinam os estados a jusante a partir do número de Mach a montante e das propriedades do gás. A segunda lei da termodinâmica exige que a entropia aumente através de um choque, o que seleciona choques de compressão com número de Mach a montante maior que um e proíbe choques de expansão. A espessura do choque é da ordem do livre caminho médio molecular, de modo que a descontinuidade é uma aproximação de meio contínuo útil para escoamentos em escalas maiores.

## Número de Mach a jusante através de um choque normal

Para um gás caloricamente perfeito com razão de calores específicos $\gamma$, o número de Mach a jusante $M_2$ atrás de um choque normal relaciona-se ao valor a montante $M_1 > 1$ por
$$M_2^2 = \frac{1 + \frac{\gamma-1}{2}M_1^2}{\gamma M_1^2 - \frac{\gamma-1}{2}}.$$
Com $\gamma = 1,4$ e $M_1 = 2,00$, o numerador é $1 + 0,2(4) = 1,8$ e o denominador é $1,4(4) - 0,2 = 5,4$, logo $M_2^2 = 0,3333$ e $M_2 = 0,577$. O escoamento a jusante é sempre subsônico para um número de Mach a montante finito; quando $M_1 \to \infty$, $M_2 \to \sqrt{(\gamma-1)/(2\gamma)}$, cerca de 0,378 para o ar. Quando $M_1 \to 1$, $M_2 \to 1$ e o choque se torna uma onda acústica fraca.

## Razão de pressão de Rankine-Hugoniot

A razão de pressão através de um choque normal é
$$\frac{p_2}{p_1} = 1 + \frac{2\gamma}{\gamma+1}(M_1^2 - 1).$$
Para $\gamma = 1,4$, $M_1 = 2,00$ e pressão a montante $p_1 = 100\text{ kPa}$, o coeficiente é $2,8/2,4 = 1,1667$ e $M_1^2 - 1 = 3$, logo $p_2/p_1 = 1 + 3,5 = 4,5$ e $p_2 = 450,0\text{ kPa}$. A pressão aumenta através do choque em proporção à pressão dinâmica a montante. A razão de densidade correspondente é
$$\frac{\rho_2}{\rho_1} = \frac{(\gamma+1)M_1^2}{(\gamma-1)M_1^2 + 2},$$
que tende a $(\gamma+1)/(\gamma-1) = 6$ para o ar quando $M_1 \to \infty$; a compressão de densidade é limitada mesmo enquanto pressão e temperatura continuam a subir.

## Aumento de entropia no choque normal

Através de um choque normal adiabático a temperatura de estagnação é constante, mas a entropia aumenta porque pressão e densidade sofrem saltos irreversíveis. Com as relações de gás ideal, $c_p = \gamma R/(\gamma-1)$, a razão de pressão $r_p$ e a razão de densidade $r_\rho$ fornecem a razão de temperatura $r_T = r_p/r_\rho$, e
$$\Delta s = c_p\ln r_T - R\ln r_p.$$
Para o ar com $\gamma = 1,4$, $R = 287\text{ J/(kg K)}$ e $M_1 = 2,00$, $r_p = 4,5$, $r_\rho = (2,4)(4)/(0,4(4)+2) = 9,6/3,6 = 2,667$, $r_T = 1,6875$, e $\Delta s = 1004,5\ln(1,6875) - 287\ln(4,5) = 93,9\text{ J/(kg K)}$. O aumento de entropia é positivo para $M_1 > 1$ e se anula em $M_1 = 1$; um choque de expansão com $M_1 < 1$ daria produção de entropia negativa e é termodinamicamente proibido.

## Definições e equações governantes

Considere um choque normal unidimensional permanente em um gás ideal caloricamente perfeito. Seja o estado 1 a montante e o estado 2 a jusante em um referencial que se move com o choque. A conservação de massa fornece $\rho_1 u_1 = \rho_2 u_2 = \dot m/A$. A conservação de quantidade de movimento no referencial do choque fornece $p_1 + \rho_1 u_1^2 = p_2 + \rho_2 u_2^2$. A conservação de energia para escoamento adiabático sem trabalho fornece $h_1 + \frac{1}{2}u_1^2 = h_2 + \frac{1}{2}u_2^2$, o que, com $h = c_p T$, diz que a temperatura de estagnação é constante. Essas três condições de salto, juntamente com a equação de estado do gás ideal e $\gamma$ constante, determinam todas as propriedades a jusante em função do estado a montante e da velocidade normal. Resolvendo algebricamente em termos do Mach a montante $M_1 = u_1/\sqrt{\gamma R T_1}$ obtêm-se as relações padrão de choque normal para $M_2^2$, $p_2/p_1$ e $\rho_2/\rho_1$ citadas acima. A razão de temperatura decorre da lei dos gases ideais $T_2/T_1 = (p_2/p_1)/(\rho_2/\rho_1)$. A variação de entropia decorre da relação de Gibbs para um gás ideal $ds = c_p\,dT/T - R\,dp/p$, integrada do estado 1 ao estado 2 como $\Delta s = c_p\ln(T_2/T_1) - R\ln(p_2/p_1)$. Substituindo as fórmulas de salto, mostra-se que $\Delta s > 0$ exatamente quando $M_1 > 1$, de modo que a segunda lei seleciona choques de compressão. A espessura do choque é determinada pela viscosidade e pela condução de calor nas equações de Navier-Stokes e é da ordem do livre caminho médio molecular, pequena o suficiente para que a idealização de salto seja excelente para a aerodinâmica em macroescala.

## Dedução

Trabalhe no referencial fixo no choque. A continuidade fornece $u_2 = u_1/\rho_r$, onde $\rho_r = \rho_2/\rho_1$. A quantidade de movimento fornece $p_2 - p_1 = \rho_1 u_1^2(1 - 1/\rho_r)$. A energia e a entalpia do gás ideal fornecem a relação de Hugoniot entre as razões de pressão e densidade: $\frac{p_2}{p_1} = \frac{(\gamma+1)\rho_r - (\gamma-1)}{(\gamma+1) - (\gamma-1)\rho_r}$. Combinando com a equação da quantidade de movimento e escrevendo $u_1^2 = M_1^2\gamma p_1/\rho_1$ obtêm-se a razão de pressão $p_2/p_1 = 1 + 2\gamma(M_1^2-1)/(\gamma+1)$ e a razão de densidade $\rho_2/\rho_1 = (\gamma+1)M_1^2/[(\gamma-1)M_1^2+2]$. O número de Mach a jusante decorre de $M_2^2 = u_2^2/(\gamma p_2/\rho_2)$; substituindo as razões de densidade e pressão, simplifica-se para a fórmula apresentada. Para $\gamma = 1,4, M_1 = 2$: $p_r = 4,5$, $\rho_r = 2,6667$, $T_r = 1,6875$, e com $c_p = 1,4(287)/0,4 = 1004,5\text{ J/(kg K)}$, $\Delta s = 1004,5\ln 1,6875 - 287\ln 4,5 = 93,9\text{ J/(kg K)}$.

## Exemplo resolvido

Ar com $\gamma = 1,4$ e $R = 287\text{ J/(kg K)}$ passa por um choque normal em $M_1 = 2,00$ com pressão a montante de $100\text{ kPa}$. Determine o número de Mach a jusante, a pressão e o aumento de entropia.
1. Mach a jusante: $M_2^2 = (1 + 0,2(4))/(1,4(4) - 0,2) = 1,8/5,4 = 0,3333$, logo $M_2 = 0,577$.
2. Razão de pressão: $p_2/p_1 = 1 + (2,8/2,4)(4-1) = 1 + 3,5 = 4,5$, logo $p_2 = 450,0\text{ kPa}$.
3. Razão de densidade: $\rho_2/\rho_1 = (2,4)(4)/(0,4(4)+2) = 9,6/3,6 = 2,667$.
4. Razão de temperatura: $T_2/T_1 = 4,5/2,667 = 1,6875$.
5. Aumento de entropia: $\Delta s = 1004,5\ln(1,6875) - 287\ln(4,5) = 93,9\text{ J/(kg K)}$.
O aumento positivo de entropia no passo 5 confirma que o choque é fisicamente admissível.

## Contraexemplo

Um estudante substitui $M_1 = 0,5$ nas fórmulas de salto do choque normal e obtém um número de Mach a jusante maior que um, com razão de pressão menor que um e um aumento de entropia negativo. Essa solução viola a segunda lei, pois a entropia não pode diminuir em um choque adiabático; ela representa um choque de expansão impossível. Apenas choques de compressão com $M_1 > 1$ satisfazem a desigualdade de entropia. Outro contraexemplo é supor que a pressão de estagnação é constante através de um choque porque o escoamento é adiabático; a temperatura de estagnação é constante, mas a irreversibilidade viscosa e térmica dentro do choque reduz a pressão de estagnação, e ignorar essa perda prevê erroneamente a recuperação na entrada.

## Erro comum

Substituir $M_1 < 1$ nas fórmulas sem verificar a entropia ou o aumento de pressão produz choques de expansão não físicos. Misturar temperaturas de estagnação e estáticas na definição do Mach ou usar graus Celsius corrompe todas as razões. Usar a razão de calores específicos $\gamma$ tanto no numerador quanto no denominador sem verificar se a fórmula já pressupõe gás caloricamente perfeito pode levar à contagem dupla. Em cálculos de entropia, usar $R$ para o ar como 287 kJ/(kg K) em vez de J/(kg K) desloca a entropia por um fator de mil. Por fim, esquecer que $M_1$ é o Mach normal a montante em relação ao choque importa em choques oblíquos, nos quais apenas a componente normal entra nas relações de choque normal.

## Conceitos relacionados

Esta aula se baseia em Dinâmica de gases compressíveis e velocidade do som e na Segunda lei da termodinâmica. Ela fornece a base para o projeto de entradas supersônicas, escoamento em bocais com choques e arrasto aerodinâmico compressível.
