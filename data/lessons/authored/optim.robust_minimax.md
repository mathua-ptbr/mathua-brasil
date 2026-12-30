# Projeto minimax robusto

O projeto robusto substitui uma estimativa pontual dos dados por um conjunto de valores plausíveis. O projeto é escolhido para minimizar a pior perda sobre esse conjunto, o que transforma uma única otimização em um problema minimax sobre a incerteza.

## O conjunto de incerteza

O conjunto codifica o que o modelador está disposto a assumir: uma caixa, uma bola ou um politopo. Um conjunto maior compra uma garantia mais forte e um desempenho médio pior, e essa troca é a principal decisão de projeto.

## Tratabilidade

Uma perda linear sobre uma caixa ou uma bola mantém o pior caso computável em forma fechada, e o problema resultante permanece linear ou cônico. Uma perda não linear arbitrária sobre um conjunto geral costuma tornar o máximo interno intratável.

## Conservadorismo

O pior caso muitas vezes é atingido em um vértice que os dados nunca produzirão. Suavizar o conjunto, ou penalizar o desvio da solução nominal, é como os praticantes evitam um projeto que é seguro e inútil.

Para verificar sua compreensão, escolha caixa, bola ou politopo, mantenha o máximo interno em forma fechada e localize o vértice do pior caso.

Um projeto minimax robusto é tão significativo quanto seu conjunto de incerteza, então o conjunto merece mais escrutínio do que o solucionador.
