# O Coeficiente de Determinação

**R-quadrado:** $R^2 = 1 - \mathrm{SSE}/\mathrm{SST}$ é a fração da variação total da resposta explicada pela regressão. Ele fica entre 0 e 1, sendo que 1 significa que os valores ajustados reproduzem os dados exatamente.

## A parcela de variação explicada

O SST mede a dispersão total da resposta em torno de sua média; o SSE mede o que a regressão deixa sem explicar. A razão entre eles é a parcela não explicada, de modo que um menos essa razão é a parcela explicada. Para uma regressão linear simples, $R^2$ também é o quadrado da correlação entre a resposta e a variável preditora.

## Resolvido: R-quadrado a partir das somas de quadrados

1. Uma regressão tem SST = 100 e SSE = 25.
2. A parcela não explicada é $25/100 = 0,25$.
3. Assim, $R^2 = 1 - 0,25 = 0,75$: a reta explica 75 por cento da variação.

## O que o R-quadrado não capta

Um $R^2$ alto não prova que o modelo está correto, e um $R^2$ baixo não prova que ele é inútil: a relação pode ser não linear, os dados podem conter valores atípicos ou a resposta pode ser genuinamente ruidosa. Acrescentar variáveis preditoras só pode aumentar o $R^2$, e é por isso que o $R^2$ ajustado e os gráficos de resíduos são analisados em conjunto com ele. Ele também não diz nada sobre causalidade.
