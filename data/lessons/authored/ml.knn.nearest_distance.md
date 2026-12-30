# Distância ao vizinho mais próximo

## Medindo até os vizinhos

Um classificador de vizinho mais próximo armazena os pontos de treino e, para uma nova consulta, encontra os que estão mais próximos dela. O rótulo é então decidido por esses vizinhos, de modo que o cálculo da distância é o método inteiro.

A distância é a euclidiana comum, e comparar distâncias ao quadrado é suficiente porque elevar ao quadrado não altera qual delas é a menor.

## Distâncias ao quadrado

A distância ao quadrado mantém a aritmética em números inteiros e evita uma raiz quadrada por ponto, o que importa quando há muitos pontos a comparar. O ponto mais próximo é o mesmo de qualquer forma, então a raiz quadrada é um custo sem nada em troca.

Para o ponto \((1, 2)\), a distância ao quadrado é 5, e um ponto de treino em \((4, 6)\) está a uma distância ao quadrado de 25, então o primeiro está mais próximo.

## Escolhendo k

Usar um vizinho faz a decisão depender de um único ponto de treino, o que é ruidoso. Usar vários e fazer uma votação é mais suave, e o número a usar é um parâmetro escolhido por validação, e não por uma fórmula.

O método não precisa de treinamento algum, o que é sua virtude e seu custo: o trabalho se desloca inteiramente para o momento da predição, e cada consulta é comparada com todos os pontos armazenados.
