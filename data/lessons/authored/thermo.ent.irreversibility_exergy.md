# Produção irreversível de entropia e trabalho perdido

Todo processo real — calor vazando através de um isolamento, fluido passando por uma válvula de estrangulamento ou atrito em um mancal — gera entropia $S_{\text{gen}} > 0$. Embora a primeira lei garanta que nenhuma energia é destruída, a segunda lei revela que a irreversibilidade destrói permanentemente o *trabalho disponível* (exergia): a energia se degrada em calor ambiente de baixa qualidade que não pode mais acionar uma turbina. O teorema de Gouy-Stodola quantifica essa penalidade de forma clara como $W_{\text{perdido}} = T_0 S_{\text{gen}}$.

## Produção de entropia na condução térmica

Quando o calor $Q > 0$ se conduz irreversivelmente de um corpo a $T_H$ para um corpo mais frio a $T_C < T_H$ sem realizar trabalho, a entropia gerada é
$$S_{\text{gen}} = \Delta S_{\text{tot}} = Q\left(\frac{1}{T_C} - \frac{1}{T_H}\right) = \frac{Q(T_H - T_C)}{T_H T_C} > 0.$$
Para uma corrente de calor estacionária $\dot{Q}$ (em watts), a taxa de produção de entropia é $\dot{S}_{\text{gen}} = \dot{Q}(1/T_C - 1/T_H)$ em $\text{W/K}$.

## Teorema do trabalho perdido de Gouy-Stodola

Em relação a um ambiente (estado morto) a temperatura fixa $T_0$, qualquer processo que gere entropia total $S_{\text{gen}} = \Delta S_{\text{sist}} + \Delta S_{\text{amb}} \ge 0$ perde uma quantidade exata de trabalho mecânico em comparação com um processo reversível entre os mesmos estados do sistema:
$$W_{\text{perdido}} = W_{\text{rev}} - W_{\text{real}} = T_0 S_{\text{gen}}.$$

## Trabalho disponível e exergia de um corpo finito

Considere um sólido de capacidade térmica constante $C$ a temperatura inicial $T_1$ cercado por um reservatório ambiente a $T_0$. Resfriar o corpo reversivelmente por meio de máquinas de Carnot infinitesimais até $T_0$ produz o trabalho máximo (sua **exergia** térmica):
$$W_{\max} = C(T_1 - T_0) - C T_0 \ln\!\left(\frac{T_1}{T_0}\right).$$
Se o corpo, em vez disso, se resfria diretamente por condução para o banho ($W_{\text{real}} = 0$), todo o $W_{\max}$ é destruído como trabalho perdido $T_0 S_{\text{gen}}$.

## Definição

A **produção de entropia** $S_{\text{gen}} = \Delta S_{\text{univ}} \ge 0$ tem unidades SI $\text{J/K}$. O **trabalho perdido** $W_{\text{perdido}} = T_0 S_{\text{gen}}$ e a **exergia (disponibilidade)** $B = (U - U_0) + P_0(V - V_0) - T_0(S - S_0)$ têm unidades SI $\text{J}$ (dimensão $\text{M L}^2\text{T}^{-2}$), em que $(T_0, P_0)$ especificam o ambiente de referência.

## Dedução

Considere um sistema que passa do estado 1 para o estado 2 trocando calor $Q_0$ com o ambiente a $T_0$ (tomando $Q_0 > 0$ entrando no sistema) e realizando trabalho real $W_{\text{real}}$. Pela primeira lei, $W_{\text{real}} = Q_0 - \Delta U$. Enquanto isso, a entropia gerada é $S_{\text{gen}} = \Delta S_{\text{sist}} - Q_0 / T_0$, logo $Q_0 = T_0 \Delta S_{\text{sist}} - T_0 S_{\text{gen}}$. Substituindo $Q_0$ na equação do trabalho, obtém-se
$$W_{\text{real}} = (-\Delta U + T_0 \Delta S_{\text{sist}}) - T_0 S_{\text{gen}}.$$
Para um processo reversível ($S_{\text{gen}} = 0$) entre os mesmos estados, $W_{\text{rev}} = -\Delta U + T_0 \Delta S_{\text{sist}}$. Subtraindo as duas expressões, obtém-se o teorema de Gouy-Stodola $W_{\text{perdido}} = W_{\text{rev}} - W_{\text{real}} = T_0 S_{\text{gen}}$. Fazendo $\Delta U = C(T_0 - T_1)$ e $\Delta S_{\text{sist}} = C \ln(T_0/T_1)$, obtém-se imediatamente a exergia do corpo finito $W_{\max} = C(T_1 - T_0) - C T_0 \ln(T_1/T_0)$.

## Exemplo resolvido

O calor $Q = 6000\text{ J}$ se conduz diretamente através de uma barra metálica de um reservatório a $T_H = 600\text{ K}$ para um sumidouro a $T_C = 400\text{ K}$, enquanto o ambiente ao redor está a $T_0 = 300\text{ K}$. Determine $S_{\text{gen}}$ e o trabalho perdido $W_{\text{perdido}}$.

A entropia gerada pela condução é
$$S_{\text{gen}} = Q\left(\frac{1}{T_C} - \frac{1}{T_H}\right) = 6000\left(\frac{1}{400} - \frac{1}{600}\right) = 6000\left(\frac{1}{1200}\right) = 5,0\text{ J/K}.$$
Pelo teorema de Gouy-Stodola,
$$W_{\text{perdido}} = T_0 S_{\text{gen}} = (300\text{ K})(5,0\text{ J/K}) = 1500\text{ J}.$$
Verificação dimensional: $\text{K}\cdot(\text{J/K}) = \text{J}$. Observe que $W_{\text{perdido}} = 1500\text{ J}$ é igual à diferença entre o trabalho de Carnot disponível a partir de $Q$ a $600\text{ K}$ ($6000 \times (1 - 300/600) = 3000\text{ J}$) e a $400\text{ K}$ ($6000 \times (1 - 300/400) = 1500\text{ J}$).

## Casos limites e validade

Quando $T_1 \to T_0$ (pequeno excesso de temperatura $\Delta T = T_1 - T_0 \ll T_0$), expandindo $\ln(1 + \Delta T/T_0) \approx \Delta T/T_0 - \Delta T^2/(2T_0^2)$ obtém-se $W_{\max} \approx C \Delta T^2 / (2T_0) > 0$, quadrático em $\Delta T$ e estritamente positivo tanto para corpos quentes ($\Delta T > 0$) quanto frios ($\Delta T < 0$). Quando $S_{\text{gen}} = 0$ (processo reversível), $W_{\text{perdido}} = 0$. A fórmula de Gouy-Stodola exige uma temperatura de estado morto $T_0$ bem definida e pressupõe que não haja reservatórios externos não modelados.

### Erro comum

Multiplicar $S_{\text{gen}}$ por $T_H$ ou $T_C$ em vez da temperatura do ambiente $T_0$ calcula incorretamente o trabalho perdido. Como $T_0$ é o sumidouro onde o calor rejeitado acaba por fim, $W_{\text{perdido}}$ sempre escala com $T_0$.

## Conceitos relacionados

Esta aula se baseia em Cálculo de entropia para gases ideais e misturas.
