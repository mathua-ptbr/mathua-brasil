# Resíduos e erro de previsão

Um resíduo mede o quão distante um valor observado está do valor previsto por um modelo ajustado. Os resíduos mostram o que a reta deixou de captar.

## Valores observados e previstos

Para uma resposta observada $y_i$ e um valor ajustado $\hat{y}_i$, o resíduo é

$$e_i = y_i - \hat{y}_i.$$

Um resíduo positivo significa que a observação está acima da reta. Um resíduo negativo significa que ela está abaixo. O valor ajustado vem da substituição do valor explicativo na equação de regressão.

## A soma dos quadrados dos resíduos

Elevar ao quadrado elimina o sinal e penaliza os erros grandes. A soma dos quadrados dos resíduos é

$$SSE = \sum_{i=1}^{n} e_i^2.$$

A reta de mínimos quadrados é a reta com a menor SSE possível para os dados dados. Uma SSE menor significa que a reta passa mais perto das observações.

## Lendo um gráfico de resíduos

Plote os resíduos em função da variável explicativa. Uma nuvem aleatória em torno de zero apoia um ajuste por reta. Um padrão curvo sugere uma relação não linear.

Um formato de funil significa que a dispersão muda com a variável explicativa. Um único ponto distante dos demais pode ser influente e vale a pena verificar.
