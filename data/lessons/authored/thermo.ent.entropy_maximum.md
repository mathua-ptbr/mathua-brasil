# Princípios do máximo de entropia e do mínimo de energia

A segunda lei faz mais do que proibir máquinas de movimento perpétuo: ela fornece um princípio variacional que determina o único estado de equilíbrio de qualquer sistema composto isolado. Quando um vínculo interno — como um pistão travado ou uma parede isolante — é liberado, a energia interna, o volume e as partículas se redistribuem até que a entropia total atinja um máximo. De forma equivalente, se a entropia total for mantida fixa, o equilíbrio minimiza a energia interna total.

## Equilíbrio térmico a partir do máximo de entropia total

Considere dois subsistemas rígidos dentro de um recipiente isolado com energia total fixa $U_{\text{tot}} = U_1 + U_2$. Permitir a troca de calor libera $U_1$, e a entropia total $S_{\text{tot}}(U_1) = S_1(U_1) + S_2(U_{\text{tot}} - U_1)$ é maximizada quando
$$\frac{dS_{\text{tot}}}{dU_1} = \left(\frac{\partial S_1}{\partial U_1}\right)_{V_1} - \left(\frac{\partial S_2}{\partial U_2}\right)_{V_2} = \frac{1}{T_1} - \frac{1}{T_2} = 0 \implies T_1 = T_2.$$

## Equilíbrio mecânico a partir da maximização da entropia

Se a parede separadora for simultaneamente diatérmica e móvel, com volume total fixo $V_{\text{tot}} = V_1 + V_2$, maximizar $S_{\text{tot}}(U_1, V_1)$ em relação a $V_1$ fornece
$$\frac{\partial S_{\text{tot}}}{\partial V_1} = \frac{P_1}{T_1} - \frac{P_2}{T_2} = 0.$$
Combinado com $T_1 = T_2$, isso impõe o equilíbrio mecânico $P_1 = P_2$. Para dois gases ideais ($n_1, n_2$ mols), o volume de equilíbrio se divide proporcionalmente: $V_1 = V_{\text{tot}} \cdot n_1/(n_1 + n_2)$.

## Concavidade da entropia e limites de estabilidade

Para que um ponto estacionário de $S_{\text{tot}}$ seja um máximo verdadeiro e não um mínimo, $S(U, V)$ deve ser uma função côncava:
$$\left(\frac{\partial^2 S}{\partial U^2}\right)_V = \frac{\partial (1/T)}{\partial U} = -\frac{1}{T^2 C_V} \le 0 \implies C_V \ge 0.$$
De modo análogo, a estabilidade mecânica exige compressibilidade isotérmica positiva $\kappa_T \ge 0$. A dualização a $S$ constante mostra que $U(S, V)$ é convexa e minimizada no equilíbrio.

## Definição

O **princípio do máximo de entropia** afirma que, entre todos os estados vinculados de um sistema isolado ($U, V, N$ fixos), o estado de equilíbrio sem vínculos maximiza $S_{\text{tot}}$ ($\text{J/K}$). O **princípio do mínimo de energia** equivalente afirma que, com $(S, V, N)$ fixos, o equilíbrio minimiza $U_{\text{tot}}$ ($\text{J}$). A estabilidade exige $C_V > 0$ e $\kappa_T > 0$.

## Dedução

Para mostrar a equivalência entre os princípios do máximo de entropia e do mínimo de energia, suponha que um sistema com $S$ fixo estivesse em equilíbrio em algum estado $X$ que *não* minimizasse $U$. Então poderíamos extrair trabalho mecânico $\Delta W > 0$ baixando $U$ a $S$ constante e imediatamente devolver esse trabalho ao sistema na forma de calor (por exemplo, por atrito), elevando sua entropia na energia total original $U$. Isso contradiria a hipótese de que $S$ já era máxima com $U$ fixo. Algebricamente, para uma perturbação $\delta U$ entre duas metades idênticas de um sistema uniforme, expandir $S(U + \delta U) + S(U - \delta U) \le 2S(U)$ até a segunda ordem fornece $(\partial^2 S/\partial U^2)_V (\delta U)^2 \le 0$. Usando $(\partial S/\partial U)_V = 1/T$ e $(\partial U/\partial T)_V = C_V$, obtém-se $(\partial^2 S/\partial U^2)_V = -1/(T^2 C_V) \le 0$, provando que $C_V \ge 0$.

## Exemplo resolvido

Um cilindro rígido isolado de volume total $V_{\text{tot}} = 0{,}060\text{ m}^3$ é dividido por um pistão móvel diatérmico. A câmara 1 contém $n_1 = 2{,}0\text{ mol}$ de gás ideal monoatômico ($C_{V,1} = \frac{3}{2}R$) inicialmente a $T_1 = 300\text{ K}$, e a câmara 2 contém $n_2 = 4{,}0\text{ mol}$ de gás ideal monoatômico inicialmente a $T_2 = 450\text{ K}$. Encontre a temperatura de equilíbrio $T_f$ e o volume da câmara $V_{1,f}$.

A conservação da energia interna total ($U_1 + U_2 = U_{\text{tot}}$) com $T_{1,f} = T_{2,f} = T_f$ fornece
$$T_f = \frac{n_1 T_1 + n_2 T_2}{n_1 + n_2} = \frac{2{,}0(300) + 4{,}0(450)}{2{,}0 + 4{,}0} = \frac{2400}{6{,}0} = 400\text{ K}.$$
O equilíbrio mecânico $P_1 = P_2$ na temperatura comum $T_f$ fornece $n_1/V_{1,f} = n_2/(V_{\text{tot}} - V_{1,f})$, logo
$$V_{1,f} = V_{\text{tot}} \frac{n_1}{n_1 + n_2} = 0{,}060\text{ m}^3 \times \frac{2{,}0}{6{,}0} = 0{,}020\text{ m}^3.$$
Verificação dimensional: $T_f$ tem unidades de $\text{K}$ e $V_{1,f}$ tem unidades de $\text{m}^3$; a igualdade de pressões fornece $P_1 = 2RT_f/0{,}020 = 4RT_f/0{,}040 = P_2$.

## Casos limites e validade

Quando $n_2 \gg n_1$, a câmara 2 atua como reservatório térmico e de pressão: $T_f \to T_2$ e $P_f \to P_2$, conectando a maximização de entropia em sistema isolado à minimização de energia livre em contato com um banho. Em sistemas astrofísicos autogravitantes (aglomerados estelares, buracos negros), forças atrativas de longo alcance quebram a extensividade e permitem capacidade térmica microcanônica negativa $C_V < 0$, na qual as estabilidades canônica e microcanônica divergem.

### Erro comum

Tentar minimizar a energia interna $U$ de um sistema em contato térmico com um banho de calor a temperatura constante ($T = \text{const}$) fornece o estado de equilíbrio errado, porque a entropia *não* é fixa quando calor pode entrar ou sair. O mínimo de energia vale com $S$ fixo; com $T$ e $V$ fixos, deve-se minimizar a energia livre de Helmholtz $F = U - TS$.

## Conceitos relacionados

Esta aula se baseia em Identidade termodinâmica fundamental e Conjuntos convexos.
