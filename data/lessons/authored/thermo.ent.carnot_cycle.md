# Ciclo de Carnot e rendimento reversível

Sadi Carnot provou um notável teorema de universalidade: nenhuma máquina térmica operando entre dois reservatórios térmicos a temperaturas $T_H$ e $T_C$ pode superar o rendimento de uma máquina reversível, e toda máquina reversível entre os mesmos dois reservatórios tem exatamente o mesmo rendimento, independentemente de sua substância de trabalho ser um gás ideal, vapor ou um sal magnético. O ciclo de Carnot realiza esse limite ideal alternando duas isotermas reversíveis com duas adiabáticas reversíveis.

## Rendimento de Carnot a partir das temperaturas dos reservatórios

Uma máquina de Carnot reversível operando entre um reservatório quente à temperatura absoluta $T_H$ e um reservatório frio a $T_C < T_H$ atinge o rendimento máximo teórico
$$\eta_C = 1 - \frac{T_C}{T_H}.$$
Qualquer máquina irreversível real operando entre os mesmos reservatórios satisfaz $\eta \le \eta_C$, com igualdade válida estritamente para operação completamente reversível.

## Razão de calor reversível e trabalho produzido

Como o ciclo de Carnot é reversível, suas transferências de calor satisfazem $Q_C / Q_H = T_C / T_H$. Consequentemente, para uma dada absorção de calor $Q_H$, o trabalho máximo e a rejeição mínima de calor são
$$W_{\max} = Q_H\left(1 - \frac{T_C}{T_H}\right), \qquad Q_{C,\min} = Q_H \frac{T_C}{T_H}.$$
Ao longo das quatro etapas (expansão isotérmica a $T_H$, expansão adiabática $T_H \to T_C$, compressão isotérmica a $T_C$, compressão adiabática $T_C \to T_H$), os dois trabalhos adiabáticos se cancelam para um gás ideal.

## Máquinas de Carnot compostas e em cascata

Quando a máquina de Carnot 1 opera de $T_H$ a $T_M$ (rendimento $\eta_1 = 1 - T_M/T_H$) e seu calor rejeitado alimenta a máquina de Carnot 2 operando de $T_M$ a $T_C$ (rendimento $\eta_2 = 1 - T_C/T_M$), o rendimento combinado é
$$\eta_{\text{tot}} = 1 - (1 - \eta_1)(1 - \eta_2) = 1 - \frac{T_M}{T_H}\frac{T_C}{T_M} = 1 - \frac{T_C}{T_H},$$
independente de $T_M$. Rendimentos iguais exigem a média geométrica $T_M = \sqrt{T_H T_C}$; trabalhos produzidos iguais exigem a média aritmética $T_M = (T_H + T_C)/2$.

## Definição

O **ciclo de Carnot** consiste em duas etapas isotérmicas reversíveis ($T_H$ e $T_C$) unidas por duas etapas adiabáticas reversíveis ($Q = 0$). O **rendimento de Carnot** $\eta_C = 1 - T_C/T_H$ é adimensional, com temperaturas absolutas $T_H > T_C > 0$ em $\text{K}$ e energias $Q_H, Q_C, W$ em $\text{J}$ obedecendo $W = Q_H - Q_C$.

## Dedução

Considere $n$ mols de um gás ideal executando um ciclo de Carnot com volumes $V_1 \to V_2$ (isotérmica a $T_H$), $V_2 \to V_3$ (adiabática $T_H \to T_C$), $V_3 \to V_4$ (isotérmica a $T_C$) e $V_4 \to V_1$ (adiabática $T_C \to T_H$). Ao longo das isotermas,
$$Q_H = n R T_H \ln\!\left(\frac{V_2}{V_1}\right), \qquad Q_C = n R T_C \ln\!\left(\frac{V_3}{V_4}\right).$$
Ao longo das duas adiabáticas reversíveis, $T_H V_2^{\gamma - 1} = T_C V_3^{\gamma - 1}$ e $T_H V_1^{\gamma - 1} = T_C V_4^{\gamma - 1}$. Dividindo essas duas equações, eliminam-se $T_H$ e $T_C$:
$$\left(\frac{V_2}{V_1}\right)^{\gamma - 1} = \left(\frac{V_3}{V_4}\right)^{\gamma - 1} \implies \frac{V_2}{V_1} = \frac{V_3}{V_4}.$$
Assim, os logaritmos se cancelam na razão $Q_C / Q_H = T_C / T_H$, resultando em $\eta_C = 1 - Q_C/Q_H = 1 - T_C/T_H$.

## Exemplo resolvido

Uma máquina de Carnot opera entre $T_H = 750\text{ K}$ e $T_C = 300\text{ K}$ e absorve $Q_H = 1200\text{ J}$ por ciclo. Encontre $\eta_C$, o trabalho produzido $W$ e o calor rejeitado $Q_C$.

Substitua as temperaturas em kelvin na fórmula de Carnot:
$$\eta_C = 1 - \frac{300\text{ K}}{750\text{ K}} = 1 - 0,40 = 0,60.$$
Então
$$W = \eta_C Q_H = 0,60 \times 1200\text{ J} = 720\text{ J}, \qquad Q_C = Q_H - W = 1200\text{ J} - 720\text{ J} = 480\text{ J}.$$
Verifique a razão reversível: $Q_C/Q_H = 480/1200 = 0,40 = 300/750 = T_C/T_H$, e todas as unidades são consistentes ($\text{K}/\text{K} = 1$, $\text{J}$ para energia).

## Casos limites e validade

Quando $T_C \to T_H$, $\eta_C \to 0$, confirmando que nenhum trabalho é possível a partir de uma única temperatura. Quando $T_C \to 0\text{ K}$, $\eta_C \to 1$, mas a terceira lei proíbe atingir $0\text{ K}$, mantendo $\eta_C < 1$ estritamente. Uma máquina de Carnot operando reversivelmente funciona infinitamente devagar, de modo que sua potência tende a zero; máquinas práticas trocam parte do rendimento por potência finita (frequentemente analisadas pelo rendimento endorreversível de Curzon-Ahlborn $1 - \sqrt{T_C/T_H}$).

### Erro comum

Substituir temperaturas em Celsius em $\eta_C = 1 - T_C / T_H$ produz rendimentos completamente errados (por exemplo, $T_C = 20^{\circ}\text{C}$ e $T_H = 100^{\circ}\text{C}$ dá um falso $80\%$ em vez do verdadeiro $1 - 293,15/373,15 = 21,4\%$). Sempre converta para kelvin primeiro.

## Conceitos relacionados

Esta aula se baseia em Segunda lei da termodinâmica: Kelvin e Clausius, Processos isotérmicos e trabalho reversível e Processos adiabáticos e relações politrópicas. Ela leva a Refrigeradores, bombas de calor e coeficientes de desempenho, Desigualdade de Clausius e entropia termodinâmica e Ciclos termodinâmicos de Otto, Diesel e Brayton.
