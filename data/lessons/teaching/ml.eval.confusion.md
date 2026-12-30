# A Matriz de Confusão

**Matriz de confusão:** Para um classificador binário, as quatro contagens são verdadeiros positivos VP, falsos positivos FP, falsos negativos FN e verdadeiros negativos VN. Toda métrica de classificação usual é uma combinação aritmética dessas quatro células.

## As quatro contagens por trás de cada métrica

As linhas da matriz são as classes reais e as colunas são as classes previstas. Um caso está na diagonal quando a previsão está correta. A acurácia é $(TP+TN)/\text{total}$, a precisão é $TP/(TP+FP)$, a revocação é $TP/(TP+FN)$, e a taxa de falsos positivos é $FP/(FP+TN)$.

## Resolvido: lendo as células

Considere $TP = 8$, $FP = 2$, $FN = 3$ e $TN = 7$.

1. Os positivos reais são $TP + FN = 11$, e os negativos reais são $FP + TN = 9$.
2. Os positivos previstos são $TP + FP = 10$, e o total é $8 + 2 + 3 + 7 = 20$.
3. As previsões corretas são $TP + TN = 15$, então a acurácia é $15/20 = 0,75$.

## Das células à precisão e à revocação

A precisão usa a coluna dos positivos previstos, $8/(8+2) = 0,8$, enquanto a revocação usa a linha dos positivos reais, $8/(8+3) \approx 0,73$. Ambas são lidas da mesma tabela, e é por isso que citar uma sem a outra esconde o compromisso que o classificador assumiu.
