# A pontuação F1

**Pontuação F1:** $F_1 = 2PR/(P+R)$, a média harmônica da precisão $P$ e da revocação $R$. Ela é alta apenas quando ambas são altas, de modo que resume um classificador que precisa capturar os positivos sem inundar as previsões positivas com falsos positivos.

## A média harmônica da precisão e da revocação

A média comum deixaria uma precisão alta compensar uma revocação minúscula: precisão 1 com revocação 0 tem média 0,5. A média harmônica pune o desequilíbrio, resultando em $2 \cdot 1 \cdot 0/(1+0) = 0$. Quando $P$ e $R$ são iguais, F1 é igual ao valor comum delas.

## Resolvido: dois valores exatos de F1

1. $P = 0,6$ e $R = 0,6$: $F_1 = 2(0,36)/1,2 = 0,6$.
2. $P = 1$ e $R = 0,6$: $F_1 = 2(0,6)/1,6 = 0,75$.
3. $P = 0,9$ e $R = 0,9$: $F_1 = 0,9$.

O segundo caso mostra o preço de uma precisão perfeita com revocação de seis décimos: F1 fica entre os dois valores, em vez de próxima de 1.

## Quando F1 é o resumo errado

F1 pondera precisão e revocação igualmente, o que é uma escolha sobre custos e não uma propriedade do classificador. Se um falso negativo for muito pior que um falso positivo, a revocação deve ter mais peso, e a pontuação F-beta faz isso. Em dados balanceados, nos quais ambos os erros custam o mesmo, a acurácia é mais fácil de interpretar.
