# Agrupamento k-médias

**k-médias:** Escolha $k$ centros, atribua cada ponto ao centro mais próximo, mova cada centro para a média dos seus pontos e repita até que as atribuições parem de mudar. Isso particiona os dados em $k$ agrupamentos sem usar rótulos.

## Atribuir, depois mover o centroide

Cada iteração tem duas etapas. A atribuição usa a distância euclidiana ao quadrado, então um ponto pertence ao centro mais próximo dele. A atualização substitui cada centro pela média, coordenada a coordenada, dos seus pontos atribuídos. Ambas as etapas só podem diminuir a soma dos quadrados dentro dos agrupamentos, então o laço termina.

## Resolvido: uma atualização de centroide

1. Os pontos $(1, 1)$, $(3, 5)$ e $(5, 3)$ são atribuídos a um agrupamento.
2. A coordenada x é $(1 + 3 + 5)/3 = 3$.
3. A coordenada y é $(1 + 5 + 3)/3 = 3$, então o novo centroide é $(3, 3)$.

## Escolha de k e quando o k-médias falha

O número de agrupamentos é um hiperparâmetro escolhido por validação ou por um gráfico de cotovelo, não pelo algoritmo. O k-médias assume que os agrupamentos são aproximadamente esféricos e de tamanhos semelhantes, e converge para um ótimo local que depende da inicialização, razão pela qual o k-means++ espalha os centros iniciais.
