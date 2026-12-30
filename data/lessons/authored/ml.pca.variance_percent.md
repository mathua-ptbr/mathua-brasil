# Variância explicada por uma componente

## Autovalores como variâncias

A análise de componentes principais encontra as direções nas quais os dados variam mais. O autovalor de uma componente é a variância dos dados ao longo dela, de modo que as componentes podem ser ordenadas pela parcela da dispersão dos dados que cada uma explica.

Com autovalores 12 e 4, a primeira componente explica 12 sobre 16, o que corresponde a 75 por cento do total.

## A parcela do total

A parcela da variância de uma componente é o seu autovalor dividido pela soma de todos eles. As parcelas somam um entre as componentes, e é por isso que elas formam uma partição da dispersão total, e não números independentes.

É essa partição que torna a análise útil para compressão: poucas componentes com parcelas grandes resumem os dados, e as demais podem ser descartadas.

## Escolher quantas componentes

A regra usual é manter componentes suficientes para atingir uma parcela escolhida da variância, como 90 por cento. A regra é uma convenção, e não um teorema, e o número adequado depende de as componentes serem usadas para compressão, para visualização ou como entrada de outro modelo.

Descartar componentes sempre perde algo, e a parcela da variância indica quanto: é o tamanho do que foi jogado fora, e não uma medida do que restou.
