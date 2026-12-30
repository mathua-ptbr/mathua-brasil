# Refrigeradores, bombas de calor e coeficientes de desempenho

Operar um ciclo de máquina térmica no sentido inverso consome trabalho mecânico externo para bombear calor de um espaço frio para um ambiente quente. O mesmo ciclo físico atua como refrigerador quando nosso objetivo é remover calor $Q_C$ do interior frio, ou como bomba de calor quando nosso objetivo é entregar calor $Q_H$ a um edifício aquecido. Como o calor útil movido pode exceder o trabalho investido, o desempenho é medido por um coeficiente de desempenho (COP) em vez de uma eficiência limitada pela unidade.

## Coeficiente de desempenho do refrigerador

Um refrigerador absorve calor $Q_C > 0$ de um reservatório frio a $T_C$, consome trabalho mecânico $W > 0$ e rejeita $Q_H = Q_C + W$ para um reservatório quente a $T_H$. Seu **coeficiente de desempenho** é a razão entre o resfriamento extraído e o trabalho gasto:
$$\text{COP}_R = \frac{Q_C}{W} = \frac{Q_C}{Q_H - Q_C}.$$

## Coeficiente de desempenho da bomba de calor

Uma bomba de calor usa o mesmo balanço de energia $Q_H = Q_C + W$ com o reservatório quente como saída desejada:
$$\text{COP}_{\text{HP}} = \frac{Q_H}{W} = \frac{Q_C + W}{W} = \text{COP}_R + 1.$$
Como $\text{COP}_{\text{HP}} > 1$ para qualquer bomba de calor real, ela entrega estritamente mais energia térmica a um ambiente do que o aquecimento resistivo direto ($\text{COP} = 1$) usando o mesmo trabalho elétrico.

## Limites de COP de Carnot e potência de resfriamento

Para um refrigerador ou bomba de calor de Carnot reversível, $Q_C/Q_H = T_C/T_H$, o que fornece os limites superiores
$$\text{COP}_{R,\max} = \frac{T_C}{T_H - T_C}, \qquad \text{COP}_{\text{HP},\max} = \frac{T_H}{T_H - T_C}.$$
Para uma taxa de resfriamento em regime estacionário $\dot{Q}_C$ (em watts), a potência mecânica mínima necessária é $\dot{W}_{\min} = \dot{Q}_C (T_H - T_C) / T_C$.

## Definição

**Coeficiente de desempenho** ($\text{COP}_R$ ou $\text{COP}_{\text{HP}}$) é uma razão positiva adimensional entre a transferência de energia térmica desejada ($Q_C$ ou $Q_H$, em $\text{J}$) e o trabalho externo fornecido ($W_{\text{in}} > 0$, em $\text{J}$). A conservação de energia ao longo de um ciclo fornece $Q_H = Q_C + W_{\text{in}}$, em que $W_{\text{in}} = -W_{\text{by}}$ em relação à convenção de sinais da máquina térmica $\Delta U = Q - W_{\text{by}}$.

## Dedução

Para qualquer ciclo invertido operando entre $T_C$ e $T_H$, a primeira lei fornece $W_{\text{in}} = Q_H - Q_C$. Pela segunda lei (desigualdade de Clausius), a variação total de entropia dos reservatórios por ciclo deve satisfazer
$$\Delta S_{\text{tot}} = \frac{Q_H}{T_H} - \frac{Q_C}{T_C} \ge 0 \implies \frac{Q_H}{Q_C} \ge \frac{T_H}{T_C}.$$
Subtraindo 1 de ambos os lados, obtém-se $(Q_H - Q_C)/Q_C \ge (T_H - T_C)/T_C$, o que se inverte para
$$\text{COP}_R = \frac{Q_C}{Q_H - Q_C} \le \frac{T_C}{T_H - T_C}.$$
Somando 1 a ambos os lados, obtém-se imediatamente $\text{COP}_{\text{HP}} = \text{COP}_R + 1 \le T_H / (T_H - T_C)$, com igualdade precisamente quando $\Delta S_{\text{tot}} = 0$ (operação de Carnot reversível).

## Exemplo resolvido

Um refrigerador de Carnot mantém uma câmara fria a $T_C = 250\text{ K}$ em uma sala a $T_H = 300\text{ K}$ enquanto remove calor a uma taxa $\dot{Q}_C = 600\text{ W}$. Determine $\text{COP}_{R,\max}$, a potência elétrica mínima fornecida $\dot{W}_{\min}$ e a taxa de calor rejeitado para a sala $\dot{Q}_H$.

Primeiro, calcule o COP do refrigerador de Carnot:
$$\text{COP}_{R,\max} = \frac{T_C}{T_H - T_C} = \frac{250\text{ K}}{300\text{ K} - 250\text{ K}} = \frac{250}{50} = 5.0.$$
A potência mínima fornecida e a taxa de rejeição de calor são
$$\dot{W}_{\min} = \frac{\dot{Q}_C}{\text{COP}_{R,\max}} = \frac{600\text{ W}}{5.0} = 120\text{ W}, \qquad \dot{Q}_H = \dot{Q}_C + \dot{W}_{\min} = 600\text{ W} + 120\text{ W} = 720\text{ W}.$$
Verificação dimensional: $\text{K}/\text{K} = 1$ para o COP e $\text{W}/1 = \text{W}$ para a potência; observe que $\dot{Q}_H/\dot{W}_{\min} = 720/120 = 6.0 = \text{COP}_R + 1$.

## Casos limites e validade

Quando $T_H - T_C \to 0$, tanto $\text{COP}_{R,\max}$ quanto $\text{COP}_{\text{HP},\max}$ divergem para $+\infty$, pois bombear calor através de um passo infinitesimal de temperatura exige trabalho desprezível. Por outro lado, quando $T_C \to 0\text{ K}$ com $T_H$ fixo, $\text{COP}_{R,\max} \to 0$, mostrando por que a refrigeração criogênica exige enorme trabalho por joule extraído. Refrigeradores reais de compressão de vapor tipicamente atingem de $30\%$ a $60\%$ do COP de Carnot devido a perdas por estrangulamento e diferenças finitas de temperatura nas serpentinas do trocador de calor.

### Erro comum

Calcular $\text{COP}_R$ como $1 - T_C/T_H$ (a fórmula da eficiência da máquina térmica) ou trocar $T_C$ e $T_H$ no numerador confunde um refrigerador com uma bomba de calor ou máquina térmica. Lembre-se: o $\text{COP}$ coloca a temperatura do calor *desejado* no numerador ($T_C$ para resfriamento, $T_H$ para aquecimento) e sempre divide por $T_H - T_C$.

## Conceitos relacionados

Esta aula se baseia no ciclo de Carnot e na eficiência reversível.
