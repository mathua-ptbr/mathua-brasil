# Perda de Entropia Cruzada

**Perda de entropia cruzada:** Para o rótulo verdadeiro $y$ em $\{0, 1\}$ e a probabilidade prevista $\hat{y}$, $\text{CE} = -y\log\hat{y} - (1-y)\log(1-\hat{y})$: o negativo do logaritmo da probabilidade atribuída à verdade. Aqui $\log$ significa o logaritmo natural, $\ln$. Para $y$ one-hot sobre as classes, $\text{CE} = -\sum_c y_c \log \hat{y}_c$.

## Resolvido: uma previsão confiante

Tome o rótulo verdadeiro 1 e a previsão 0,8:
1. Apenas o termo $y=1$ sobrevive: $\text{CE} = -\log 0,8$.
2. Calcule: $-\log 0,8 \approx 0,22$.
3. Aumente a confiança para a previsão 0,95 e o custo cai para cerca de 0,05, recompensa pela confiança calibrada.

Assim, a entropia cruzada mede a surpresa: uma verdade provável custa pouco, uma verdade improvável custa muito.

## Resolvido: confiante e errado

Tome o rótulo verdadeiro 1 e a previsão 0,1:
1. Calcule: $\text{CE} = -\log 0,1 \approx 2,30$, dez vezes o custo de prever 0,8.
2. Reduza para 0,01 e o custo dobra novamente para cerca de 4,61; conforme $\hat{y} \to 0$, a perda cresce sem limite.
3. Compare com o EQM no mesmo par: $(0,1-1)^2 = 0,81$, limitado por mais confiante que seja o erro.

Assim, a entropia cruzada pune erros confiantes muito mais severamente do que o erro quadrático, e é por isso que a classificação treina com ela: probabilidades, não distâncias.

## Quando a entropia cruzada engana

Em dados ruidosos ou mal rotulados, a penalidade sem limite persegue rótulos ruins: um rótulo invertido com previsão 0,99 paga cerca de 4,61 e arrasta a fronteira. A suavização de rótulos ou perdas robustas a ruído limitam essa atração; use a entropia cruzada quando os rótulos forem confiáveis.
