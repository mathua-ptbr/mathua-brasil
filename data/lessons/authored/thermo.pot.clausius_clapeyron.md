# Inclinação da coexistência de Clausius-Clapeyron

Aumente a pressão sobre a água em ebulição dentro de uma panela de pressão e seu ponto de ebulição sobe; comprima o gelo sob alta pressão e seu ponto de fusão cai ligeiramente. A **equação de Clapeyron** explica ambos os efeitos quantitativamente a partir de um único princípio: mover-se ao longo de uma curva de coexistência de fases deve manter iguais os potenciais químicos de ambas as fases. Combinar essa inclinação exata com a aproximação de gás ideal para o vapor produz a **equação de Clausius-Clapeyron**, que governa curvas exponenciais de pressão de vapor em física, química e meteorologia.

## Inclinação de coexistência dP/dT a partir do calor latente e do salto de volume

Ao longo de qualquer fronteira de fase de primeira ordem entre as fases 1 e 2 à temperatura $T$ com calor latente molar (ou específico) $L = T(s_2 - s_1) = \Delta h > 0$ e salto de volume $\Delta v = v_2 - v_1$, a curva de coexistência $P(T)$ tem inclinação exata
$$\frac{dP}{dT} = \frac{\Delta s}{\Delta v} = \frac{L}{T\,\Delta v}.$$
Quando $\Delta v > 0$ (na maioria das fusões e em todas as transições de vaporização), $dP/dT > 0$; quando $\Delta v < 0$ (como quando o gelo se funde em água líquida mais densa), $dP/dT < 0$.

## Curva integrada de pressão de vapor para vapor ideal

Para a coexistência líquido-vapor ou sólido-vapor muito abaixo do ponto crítico, $v_{\text{gás}} \gg v_{\text{cond}}$ de modo que $\Delta v \approx v_{\text{gás}} = RT/P$. Substituindo na equação de Clapeyron, obtém-se
$$\frac{d(\ln P)}{dT} = \frac{L_m}{R T^2}.$$
Assumindo calor latente molar constante $L_m$, a integração resulta na **relação de Clausius-Clapeyron**:
$$\ln\!\left(\frac{P_2}{P_1}\right) = -\frac{L_m}{R}\left(\frac{1}{T_2} - \frac{1}{T_1}\right).$$

## Deslocamento do ponto de fusão e de ebulição com a pressão

Para transições sólido-líquido em que $\Delta v$ é pequeno e praticamente constante, inverter a inclinação de Clapeyron fornece o deslocamento linear do ponto de fusão sob variação de pressão $\Delta P$:
$$\Delta T_m \approx \frac{T_m\,\Delta v}{L}\,\Delta P.$$

## Definição

A **equação de Clapeyron** é $dP/dT = L/(T\Delta v)$, em que $dP/dT$ tem unidades SI $\text{Pa/K}$, o calor latente molar $L_m = \Delta h$ tem unidades $\text{J/mol}$ (ou calor latente específico $\ell$ em $\text{J/kg}$), $T$ está em $\text{K}$ e $\Delta v$ tem unidades correspondentes $\text{m}^3/\text{mol}$ (ou $\text{m}^3/\text{kg}$).

## Dedução

Ao longo da curva de coexistência entre as fases $\alpha$ e $\beta$, $\mu^{\alpha}(T, P) = \mu^{\beta}(T, P)$ em $(T, P)$ e também em $(T + dT, P + dP)$. Portanto $d\mu^{\alpha} = d\mu^{\beta}$. Pela relação de Gibbs-Duhem para um componente $d\mu = -s\,dT + v\,dP$, igualando os diferenciais obtém-se
$$-s^{\alpha}\,dT + v^{\alpha}\,dP = -s^{\beta}\,dT + v^{\beta}\,dP \implies (v^{\beta} - v^{\alpha})\,dP = (s^{\beta} - s^{\alpha})\,dT.$$
Resolvendo para $dP/dT$ e substituindo $s^{\beta} - s^{\alpha} = L/T$, obtém-se $dP/dT = L/(T\Delta v)$. Fazendo $\Delta v \approx RT/P$ para um vapor ideal, obtém-se $(1/P)\,dP/dT = L_m/(RT^2)$, que integra diretamente para $\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$.

## Exemplo resolvido

A $T_m = 273\text{ K}$, o gelo se funde com calor latente específico $\ell = 3,34 \times 10^5\text{ J/kg}$ e variação de volume específico $\Delta v = v_{\text{líq}} - v_{\text{gelo}} = -9,1 \times 10^{-5}\text{ m}^3/\text{kg}$. Encontre $dP/dT$ e o deslocamento do ponto de fusão quando a pressão aumenta em $\Delta P = 1,0 \times 10^7\text{ Pa}$ ($10\text{ MPa}$).

Calcule a inclinação exata de Clapeyron:
$$\frac{dP}{dT} = \frac{\ell}{T_m\,\Delta v} = \frac{3,34 \times 10^5\text{ J/kg}}{(273\text{ K})(-9,1 \times 10^{-5}\text{ m}^3/\text{kg})} = -1,34 \times 10^7\text{ Pa/K}.$$
Assim, um aumento de pressão de $10\text{ MPa}$ desloca a temperatura de fusão em
$$\Delta T_m \approx \frac{\Delta P}{dP/dT} = \frac{1,0 \times 10^7\text{ Pa}}{-1,34 \times 10^7\text{ Pa/K}} = -0,74\text{ K}.$$
Verificação dimensional: $(\text{J/kg})/[(\text{K})(\text{m}^3/\text{kg})] = \text{J}/(\text{K}\cdot\text{m}^3) = \text{Pa/K}$.

## Casos limites e validade

Quando $T \to 0\text{ K}$, a terceira lei força $\Delta s \to 0$ enquanto $\Delta v$ permanece finito, de modo que $dP/dT \to 0$: toda curva de coexistência se aproxima de $T = 0$ horizontalmente (observado de forma dramática no hélio líquido). Próximo do ponto crítico líquido-vapor $T \to T_c$, tanto $L \to 0$ quanto $\Delta v \to 0$ enquanto sua razão permanece finita, mas a aproximação de Clausius-Clapeyron para vapor ideal falha gravemente ali porque $v_L \approx v_V$ e o gás é altamente não ideal.

### Erro comum

Usar a fórmula integrada de Clausius-Clapeyron $\ln(P_2/P_1) = -(L_m/R)(1/T_2 - 1/T_1)$ para a *fusão sólido-líquido* falha completamente porque nenhuma das fases é um gás ideal e $v_{\text{líq}}$ não é desprezível em comparação com $v_{\text{sólido}}$. Use a inclinação exata de Clapeyron $L/(T\Delta v)$ para a fusão.

## Conceitos relacionados

Esta aula se baseia em Coexistência de fases e regra das fases de Gibbs e Entalpia e estrangulamento de Joule-Thomson. Ela leva diretamente a Diagramas de fase, pontos críticos e construção de Maxwell.
