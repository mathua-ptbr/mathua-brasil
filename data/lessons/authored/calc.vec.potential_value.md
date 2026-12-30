# Calculando um potencial

## Recuperando o potencial

Quando um campo passa no teste das derivadas parciais cruzadas, ele é o gradiente de uma função, e essa função é encontrada integrando uma componente e igualando a outra. Para \((2x, 2y)\), integrar \(2x\) em \(x\) dá \(x^2\) mais uma função de \(y\), e comparar a derivada em \(y\) disso com \(2y\) mostra que a função é \(y^2\).

O resultado é \(x^2 + y^2\), com uma constante arbitrária ainda a ser determinada.

## Usando a condição inicial

Um único valor conhecido elimina a constante. Se o potencial deve ser zero na origem, então a constante é zero e o potencial em \((3, 4)\) é \(9 + 16 = 25\).

Esse valor também é o que uma integral de linha do campo da origem até esse ponto retorna, o que é o uso prático de um potencial: ele substitui uma integral ao longo de um caminho por duas avaliações.

## Por que a constante importa

A constante altera o potencial, mas não qualquer diferença de potenciais, então ela nunca altera uma integral de linha entre dois pontos. Fixá-la é uma convenção que torna a função unívoca, em vez de um fragmento de física.
