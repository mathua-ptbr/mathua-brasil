# Lei da ação das massas na termodinâmica química

Quando gases ou solutos reagentes atingem o equilíbrio químico a temperatura e pressão constantes, os reagentes não desaparecem completamente: em vez disso, as conversões direta e inversa se equilibram em uma composição que minimiza a energia livre de Gibbs total. Minimizar $G$ em relação ao grau de avanço da reação produz a **lei da ação das massas**, fixando uma única constante de equilíbrio $K(T)$ dependente da temperatura que controla os rendimentos de produtos em química, combustão e astrofísica.

## Energia de Gibbs de reação e constante de equilíbrio K

Para uma reação química $\sum_i \nu_i A_i = 0$ (com $\nu_i > 0$ para produtos e $\nu_i < 0$ para reagentes), a energia de Gibbs de reação é $\Delta_r G = \sum_i \nu_i \mu_i = \Delta_r G^0 + RT \ln Q$, onde $Q = \prod_i (P_i / P^0)^{\nu_i}$ é o quociente de reação. No equilíbrio ($\Delta_r G = 0$, $Q = K$),
$$\Delta_r G^0 = -RT \ln K, \qquad K = \exp\!\left(-\frac{\Delta_r G^0}{RT}\right).$$
Quando $Q < K$, $\Delta_r G < 0$ e a reação avança no sentido direto; quando $Q > K$, ela avança no sentido inverso.

## Lei da ação das massas para pressões parciais na fase gasosa

Para uma mistura de gases ideais em equilíbrio, a constante de equilíbrio em pressões $K_p$ satisfaz a **lei da ação das massas**:
$$K_p(T) = \prod_i \left(\frac{P_i}{P^0}\right)^{\nu_i}.$$
Se a pressão total varia com $T$ fixo, as pressões parciais $P_i = x_i P$ se deslocam de acordo com o princípio de Le Chatelier sempre que $\Delta \nu = \sum_i \nu_i \neq 0$.

## Dependência de K com a temperatura pela equação de van 't Hoff

Derivando $\ln K = -\Delta_r G^0/(RT) = -\Delta_r H^0/(RT) + \Delta_r S^0/R$ em relação a $T$, obtém-se a **equação de van 't Hoff**:
$$\frac{d(\ln K)}{dT} = \frac{\Delta_r H^0}{R T^2} \implies \ln\!\left(\frac{K_2}{K_1}\right) = -\frac{\Delta_r H^0}{R}\left(\frac{1}{T_2} - \frac{1}{T_1}\right).$$
Aumentar $T$ aumenta $K$ para reações endotérmicas ($\Delta_r H^0 > 0$) e diminui $K$ para reações exotérmicas ($\Delta_r H^0 < 0$).

## Definição

O **grau de avanço da reação** $\xi$ ($\text{mol}$) acompanha as variações de composição por meio de $dn_i = \nu_i\,d\xi$. A **energia de Gibbs padrão de reação** $\Delta_r G^0 = \sum_i \nu_i \mu_i^0(T)$ e a **entalpia padrão de reação** $\Delta_r H^0$ têm unidades SI $\text{J/mol}$, enquanto a **constante de equilíbrio termodinâmica** $K$ e o quociente de reação $Q$ são estritamente adimensionais (referenciados à pressão padrão $P^0 = 10^5\text{ Pa}$).

## Dedução

Com $T$ e $P$ fixos, o diferencial total de Gibbs para uma mistura reagente é $dG = \sum_i \mu_i\,dn_i = \left(\sum_i \nu_i \mu_i\right) d\xi$. O equilíbrio exige $(\partial G/\partial \xi)_{T,P} = \sum_i \nu_i \mu_i = 0$. Substituindo o potencial químico do gás ideal $\mu_i = \mu_i^0(T) + RT \ln(P_i / P^0)$, obtém-se
$$\sum_i \nu_i \mu_i^0(T) + RT \sum_i \nu_i \ln\!\left(\frac{P_i}{P^0}\right) = 0 \implies \Delta_r G^0 + RT \ln\prod_i \left(\frac{P_i}{P^0}\right)^{\nu_i} = 0.$$
Exponenciando, resulta $\prod_i (P_i/P^0)^{\nu_i} = \exp(-\Delta_r G^0/(RT)) \equiv K(T)$. Aplicando a identidade de Gibbs-Helmholtz $\partial(\Delta_r G^0/T)/\partial T = -\Delta_r H^0/T^2$, obtém-se imediatamente $d(\ln K)/dT = \Delta_r H^0/(RT^2)$.

## Exemplo resolvido

Considere a dissociação gasosa $A_2(g) \rightleftharpoons 2A(g)$ com $K_p = 4.0$ a $T = 500\text{ K}$ (referenciada a $P^0 = 1.0\text{ bar}$). Determine $\Delta_r G^0$ e encontre a pressão parcial de equilíbrio $P_A$ se $P_{A_2} = 0.25\text{ bar}$.

Usando $R = 8.314\text{ J/(mol}\cdot\text{K)}$ e $\ln 4 \approx 1.3863$:
$$\Delta_r G^0 = -RT\ln K_p = -(8.314)(500)(1.3863) = -5763\text{ J/mol} = -5.76\text{ kJ/mol}.$$
Pela lei da ação das massas, $K_p = (P_A/P^0)^2 / (P_{A_2}/P^0)$:
$$\left(\frac{P_A}{P^0}\right)^2 = K_p \left(\frac{P_{A_2}}{P^0}\right) = 4.0 \times 0.25 = 1.00 \implies P_A = 1.00\text{ bar}.$$
Verificação dimensional: $P_i/P^0$ é adimensional, compatível com $K_p$ adimensional, e $RT$ fornece $\text{J/mol}$ para $\Delta_r G^0$.

## Casos limites e validade

Quando $\Delta_r G^0 \ll -RT$, $K \gg 1$ e o equilíbrio está fortemente deslocado para os produtos; quando $\Delta_r G^0 \gg +RT$, $K \ll 1$ e quase nenhum produto se forma. Quando $\Delta \nu = 0$ (mesmo número de mols de gás em ambos os lados, como em $\text{H}_2 + \text{I}_2 \rightleftharpoons 2\text{HI}$), variar a pressão total deixa as frações molares de equilíbrio invariantes. Para gases reais a altas pressões ou soluções iônicas concentradas, as pressões parciais devem ser substituídas por fugacidades ou atividades para levar em conta as interações intermoleculares.

### Erro comum

Pensar que $\Delta_r G^0 = 0$ no equilíbrio químico confunde a energia de Gibbs de reação *padrão* $\Delta_r G^0$ com a energia de Gibbs de reação *efetiva* $\Delta_r G$. No equilíbrio, $\Delta_r G = 0$, enquanto $\Delta_r G^0 = -RT \ln K$ é não nulo sempre que $K \neq 1$.

## Conceitos relacionados

Esta aula se baseia em Potencial químico e equilíbrio difusivo.
