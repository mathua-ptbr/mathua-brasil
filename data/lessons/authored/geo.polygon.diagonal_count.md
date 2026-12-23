# Contagem de diagonais de polígonos

## Contagem de diagonais

Uma diagonal une dois vértices não adjacentes de um polígono. De cada vértice partem n - 3 diagonais, e cada diagonal é contada duas vezes, então o total é n(n - 3)/2.

A fórmula se aplica a polígonos convexos e a polígonos simples contados combinatorialmente. Ela conta segmentos, não cruzamentos.

## Recuperando o número de lados

Se o número de diagonais é conhecido, resolva n(n - 3)/2 = D. A solução inteira positiva é o número de lados. Uma estimativa rápida coloca n entre a raiz quadrada de 2D e esse valor mais 3.

Verifique a solução substituindo-a de volta na fórmula. Uma solução não inteira significa que o número de diagonais dado não pertence a um polígono.

## Todos os segmentos

O número total de segmentos que unem pares de vértices é n(n - 1)/2. Isso inclui os n lados e todas as diagonais. Subtraindo os n lados, obtém-se a contagem de diagonais.

As duas fórmulas são consistentes. Use a fórmula do total de segmentos como verificação da fórmula das diagonais.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
