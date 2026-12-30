# Ciclos termodinâmicos de Otto, Diesel e Brayton

Motores de combustão interna reais e turbinas a gás não seguem as isotermas de Carnot porque transferir calor rapidamente a temperatura constante é mecanicamente impraticável. Em vez disso, carros com ignição por centelha seguem o **ciclo de Otto**, motores de ignição por compressão seguem o **ciclo de Diesel** e turbinas a jato seguem o **ciclo de Brayton**. Modelos idealizados de ar-padrão tratam o fluido de trabalho como um gás ideal com $\gamma$ constante, transformando cada ciclo em quatro etapas reversíveis de forma fechada cujos rendimentos dependem diretamente da razão de compressão ou de pressão geométrica.

## Rendimento térmico do ciclo de Otto padrão a ar

O ciclo de Otto consiste em compressão isentrópica ($1 \to 2$, razão de compressão $r = V_1/V_2$), adição de calor isocórica ($2 \to 3$), expansão isentrópica ($3 \to 4$) e rejeição de calor isocórica ($4 \to 1$). Seu rendimento depende apenas de $r$ e $\gamma$:
$$\eta_{\text{Otto}} = 1 - \frac{1}{r^{\gamma - 1}}.$$

## Rendimento do ciclo de Brayton a partir da razão de pressão

O ciclo de Brayton (usado em turbinas a gás) substitui as duas isocóricas por duas isobáricas: compressão isentrópica de $P_1$ a $P_2$ (razão de pressão $r_p = P_2/P_1$), adição de calor isobárica, expansão isentrópica na turbina de volta a $P_1$ e rejeição de calor isobárica. Seu rendimento térmico é
$$\eta_{\text{Brayton}} = 1 - r_p^{(1 - \gamma)/\gamma}.$$

## Razão de corte e trabalho do ciclo de Diesel

No ciclo de Diesel, o combustível inflama a pressão constante enquanto o volume se expande de $V_2$ a $V_3$, definindo a **razão de corte** $r_c = V_3 / V_2 > 1$ juntamente com a razão de compressão $r = V_1 / V_2$. Seu rendimento é
$$\eta_{\text{Diesel}} = 1 - \frac{1}{r^{\gamma - 1}}\left[\frac{r_c^{\gamma} - 1}{\gamma(r_c - 1)}\right].$$
Como $(r_c^\gamma - 1)/[\gamma(r_c - 1)] > 1$ para $r_c > 1$, um motor de Otto é mais eficiente que um motor de Diesel na mesma $r$, embora motores Diesel reais operem com $r$ muito maior sem detonação do combustível.

## Definição

A **razão de compressão** é $r = V_{\max}/V_{\min} > 1$, a **razão de pressão** é $r_p = P_{\max}/P_{\min} > 1$ e a **razão de corte** é $r_c = V_3/V_2 \ge 1$ (todas adimensionais). O rendimento térmico do ciclo $\eta = W_{\text{net}}/Q_{\text{in}}$ é adimensional, com $W_{\text{net}} = Q_{\text{in}} - Q_{\text{out}}$ em $\text{J}$ e índice adiabático $\gamma = C_P/C_V > 1$.

## Dedução

Para o ciclo de Otto, o calor entra ao longo da isocórica $2 \to 3$ como $Q_{\text{in}} = n C_V (T_3 - T_2)$ e sai ao longo de $4 \to 1$ como $Q_{\text{out}} = n C_V (T_4 - T_1)$. Assim,
$$\eta_{\text{Otto}} = 1 - \frac{Q_{\text{out}}}{Q_{\text{in}}} = 1 - \frac{T_4 - T_1}{T_3 - T_2}.$$
Ao longo das duas etapas isentrópicas com $V_1/V_2 = V_4/V_3 = r$, temos $T_2 = T_1 r^{\gamma - 1}$ e $T_3 = T_4 r^{\gamma - 1}$. Colocando $r^{\gamma - 1}$ em evidência no denominador, obtemos
$$T_3 - T_2 = r^{\gamma - 1}(T_4 - T_1) \implies \eta_{\text{Otto}} = 1 - \frac{1}{r^{\gamma - 1}}.$$
Uma dedução idêntica para o ciclo de Brayton usando $Q_{\text{in}} = n C_P (T_3 - T_2)$, $Q_{\text{out}} = n C_P (T_4 - T_1)$ e $T_2/T_1 = T_3/T_4 = r_p^{(\gamma-1)/\gamma}$ produz $\eta_{\text{Brayton}} = 1 - r_p^{(1-\gamma)/\gamma}$.

## Exemplo resolvido

Um motor de Otto padrão a ar opera com ar diatômico ($\gamma = 1.4$), razão de compressão $r = 8.0$ e calor fornecido $Q_{\text{in}} = 1500\text{ J}$ por ciclo. Calcule $\eta_{\text{Otto}}$ e o trabalho líquido $W_{\text{net}}$ por ciclo.

Calcule $r^{\gamma - 1} = 8.0^{0.4} = (2^3)^{0.4} = 2^{1.2} \approx 2.2974$:
$$\eta_{\text{Otto}} = 1 - \frac{1}{2.2974} = 1 - 0.4353 = 0.5647\text{ (56,5\%)}.$$
O trabalho líquido por ciclo é
$$W_{\text{net}} = \eta_{\text{Otto}} Q_{\text{in}} = 0.5647 \times 1500\text{ J} = 847.1\text{ J}.$$
Verificação dimensional: $r$ e $\gamma$ são adimensionais, resultando em $\eta_{\text{Otto}}$ adimensional e trabalho em $\text{J}$.

## Casos limites e validade

No limite $r_c \to 1^+$ (duração da queima a pressão constante tendendo a zero), a regra de L'Hôpital fornece $(r_c^\gamma - 1)/[\gamma(r_c - 1)] \to 1$, de modo que o rendimento de Diesel se reduz suavemente ao rendimento de Otto. Quando $r \to 1$ (sem compressão), $\eta_{\text{Otto}} \to 0$. Os três rendimentos permanecem estritamente abaixo do rendimento de Carnot $1 - T_{\min}/T_{\max}$ porque o calor é absorvido ao longo de um intervalo de temperatura crescente, e não a uma única temperatura de pico $T_{\max}$. Motores reais ficam ainda mais abaixo dos valores de ar-padrão devido ao atrito, perda de calor pelas paredes do cilindro e dependência de $\gamma(T)$ com a temperatura.

### Erro comum

Comparar diretamente o rendimento de um motor de Otto $1 - r^{1-\gamma}$ com $1 - T_1/T_3$ e supor que deveriam coincidir ignora que $T_2 = T_1 r^{\gamma-1} < T_3$; o rendimento de Otto é igual a $1 - T_1/T_2$, que é estritamente menor que o limite de Carnot $1 - T_1/T_3$.

## Conceitos relacionados

Esta aula se baseia em Ciclo de Carnot e rendimento reversível e em Processos adiabáticos e relações politrópicas.
