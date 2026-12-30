# Curvas ROC e Métricas de Avaliação

**Curva ROC:** Para um classificador, plote a taxa de verdadeiros positivos $\text{TPR} = TP/(TP+FN)$ contra a taxa de falsos positivos $\text{FPR} = FP/(FP+TN)$ enquanto varre o limiar de decisão do mais rigoroso ao mais brando. A área sob a curva (AUC) resume a qualidade de ordenação em um único número.

## Resolvido: um ponto de limiar

Considere um classificador que pontua 10 positivos e 90 negativos, com limiar definido de modo que 8 positivos e 10 negativos passem:
1. Verdadeiros positivos 8, falsos negativos 2: $\text{TPR} = 8/(8+2) = 0,8$.
2. Falsos positivos 10, verdadeiros negativos 80: $\text{FPR} = 10/(10+80) \approx 0,11$.
3. Esse limiar contribui com o ponto (0,11; 0,8) para a curva ROC; varrer todos os limiares traça a curva completa de (0, 0) a (1, 1).

Assim, cada limiar é um ponto de compromisso: cortes mais rigorosos reduzem ambas as taxas, cortes mais brandos elevam ambas.

## Resolvido: lendo a AUC

Considere a curva finalizada com AUC 0,85:
1. A AUC é igual a $P(\text{score(pos)} > \text{score(neg)})$: um positivo aleatório supera um negativo aleatório com probabilidade 0,85.
2. AUC 1 significa separação perfeita, algum limiar separa as classes de forma limpa.
3. AUC 0,5 é a diagonal: não melhor que o palpite aleatório; abaixo de 0,5 é pior que o aleatório (inverta a predição).

Assim, a AUC se lê como probabilidade de ordenação, não como acurácia: ela ignora a escolha do limiar e recompensa ordenar positivos acima de negativos.

## Quando a ROC engana

Com 990 negativos e 10 positivos, 99 falsos positivos ainda dão $\text{FPR} = 0,1$, a curva parece boa enquanto a precisão é 10/109, menos de 10 por cento. Em dados desbalanceados, leia curvas de precisão-revocação em vez disso: elas expõem a enxurrada de falsos positivos que a ROC dilui.
