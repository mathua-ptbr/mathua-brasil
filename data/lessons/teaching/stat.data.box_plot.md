# Box plots e o resumo de cinco números

Um box plot exibe um conjunto de dados por meio de cinco números: o mínimo, o quartil inferior, a mediana, o quartil superior e o máximo.

## O resumo de cinco números

Ordene os dados primeiro. A mediana divide os dados em duas metades. O quartil inferior $Q_1$ é a mediana da metade inferior. O quartil superior $Q_3$ é a mediana da metade superior.

Para $2, 4, 6, 8, 10, 12, 14$, a mediana é 8. A metade inferior é $2, 4, 6$, cuja mediana é 4. A metade superior é $10, 12, 14$, cuja mediana é 12. O resumo de cinco números é $2, 4, 8, 12, 14$.

A caixa vai de $Q_1$ até $Q_3$. A linha dentro da caixa marca a mediana. Os bigodes alcançam o menor e o maior valores que não são valores atípicos.

## Quartis e o intervalo interquartil

O intervalo interquartil é

$$IQR = Q_3 - Q_1.$$

Ele mede a dispersão da metade central dos dados. No exemplo, $IQR = 12 - 4 = 8$.

O IIQ é resistente a valores extremos porque ignora o quarto mais baixo e o quarto mais alto dos dados.

## Cercas para valores atípicos

Um valor é um possível valor atípico quando está abaixo de

$$Q_1 - 1{,}5\,IQR$$

ou acima de

$$Q_3 + 1{,}5\,IQR.$$

Para o exemplo, as cercas são $4 - 12 = -8$ e $12 + 12 = 24$. Um valor de 30 estaria acima da cerca superior e seria representado como um ponto separado.

Sempre informe a regra que você usou. Diferentes programas de computador às vezes calculam os quartis de maneiras ligeiramente diferentes.
