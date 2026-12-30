# Regressão Logística

**Regressão logística:** Modela a probabilidade de um rótulo binário como $\sigma(w \cdot x + b)$, em que $\sigma$ é a sigmoide. O escore linear decide a direção e a sigmoide o transforma em uma probabilidade, de modo que o modelo é um classificador linear com saída probabilística.

## Um escore linear transformado em probabilidade

O treinamento escolhe $w$ e $b$ para tornar os rótulos observados prováveis, o que é o mesmo que minimizar a entropia cruzada. O modelo não é uma regressão sobre o próprio rótulo: ajustar uma reta aos alvos 0/1 com erro quadrático produz previsões fora do intervalo unitário, enquanto a sigmoide as mantém dentro dele.

## Resolvido: classificar no limiar de 0,5

1. Um ponto tem escore $w \cdot x + b = 2$.
2. A sigmoide dá $\sigma(2) \approx 0,88$, acima do limiar.
3. Logo, o ponto é classificado como positivo; um escore de $-2$ dá cerca de 0,12 e a classe negativa.

O limiar 0,5 é o escore zero, porque $\sigma(0) = 0,5$.

## Por que a fronteira permanece linear

A classe prevista muda exatamente onde $\sigma(w \cdot x + b) = 0,5$, que é onde $w \cdot x + b = 0$: um hiperplano. A probabilidade é não linear nas entradas, mas a fronteira de decisão não é, e é por isso que a regressão logística é chamada de classificador linear.
