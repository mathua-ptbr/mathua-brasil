# Caminhos em reticulado

## Caminhos mais curtos em uma grade

Um caminho mais curto de \((0,0)\) até \((m,n)\) que dá passos apenas para a direita e para cima usa exatamente \(m\) passos para a direita e \(n\) passos para cima, em alguma ordem. Escolher quais das \(m+n\) posições contêm os passos para a direita determina o caminho, então o número é

\[\binom{m+n}{m}.\]

Até \((3,2)\) há \(\binom{5}{3} = 10\) caminhos.

## Palavras e caminhos

A mesma contagem é o número de palavras com \(m\) de uma letra e \(n\) de outra, que é o caso mais simples do coeficiente multinomial. A correspondência entre caminhos e palavras é o que faz dos caminhos em reticulado o modelo usual para um problema de contagem que parece geométrico.

## Caminhos que permanecem de um lado

Se um caminho não pode cruzar a diagonal, a contagem muda de um coeficiente binomial para um número de Catalan: os caminhos de \((0,0)\) até \((n,n)\) que nunca sobem acima da diagonal são o \(n\)-ésimo número de Catalan, pelo princípio da reflexão. É a mesma reflexão que conta cadeias balanceadas de parênteses, vista como figura em vez de como palavra.
