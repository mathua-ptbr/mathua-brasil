# A razão da região de confiança

Um método de região de confiança constrói um modelo quadrático, restringe o passo a uma bola e então compara a redução prevista com a redução real. Essa razão decide se o passo é aceito e se o raio cresce, diminui ou permanece. A razão é o sinal de realimentação que mantém o modelo honesto.

## Calculando a razão

O numerador é a redução real no objetivo do ponto atual até o ponto de teste. O denominador é a redução prevista pelo modelo quadrático ao longo do mesmo passo. A razão é o primeiro dividido pelo segundo. Uma razão próxima de um significa que o modelo é preciso; uma razão próxima de zero ou negativa significa que não é.

## Aceitando ou rejeitando um passo

Uma regra comum aceita o passo quando a razão ultrapassa um pequeno limiar e o rejeita caso contrário. Um passo rejeitado deixa o ponto inalterado e reduz o raio. A aceitação não exige uma razão igual a um, apenas concordância suficiente para que o progresso seja real.

## Atualizando o raio

Uma razão alta expande o raio, uma razão moderada o mantém e uma razão baixa o contrai. Os limiares e fatores são parâmetros, e a lógica é a mesma em toda implementação. A sequência de raios registra o quanto o modelo conquistou o direito de ser confiável.

A razão transforma um modelo em um passo controlado. É por isso que os métodos de região de confiança são robustos quando a curvatura muda rapidamente e por que seus parâmetros têm um significado claro.
