# Detecção de valores atípicos

Um valor atípico (outlier) é um valor que está muito distante do restante dos dados. Pode ser uma observação extrema genuína ou um erro de registro, portanto a detecção não é o mesmo que a exclusão.

## O que é um valor atípico

Não existe um ponto de corte universal. Um valor pode ser incomum em um conjunto de dados e comum em outro. Sempre compare um valor suspeito com a dispersão e o contexto das demais observações.

Um valor atípico pode alterar substancialmente a média e o desvio padrão. A mediana e o intervalo interquartil são mais resistentes a valores extremos.

## A cerca do intervalo interquartil

Ordene os dados e encontre o primeiro quartil $Q_1$ e o terceiro quartil $Q_3$. O intervalo interquartil é

$$IQR = Q_3 - Q_1.$$

A cerca inferior é $Q_1 - 1,5\,IQR$ e a cerca superior é $Q_3 + 1,5\,IQR$. Valores fora das cercas são sinalizados como possíveis valores atípicos.

## Decidindo o que fazer

Não exclua um valor apenas porque ele está fora de uma cerca. Primeiro verifique a medição e o contexto. Uma observação extrema genuína pode ser a parte mais informativa dos dados.

Se um valor for removido ou corrigido, relate a decisão e mostre a análise com e sem ele quando a conclusão mudar.
