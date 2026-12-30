# Diferenças finitas para derivadas numéricas

As diferenças finitas aproximam derivadas a partir de valores da função em pontos próximos. A escolha dos pontos controla a precisão e a ordem do erro.

## Diferença avançada

A diferença avançada é \((f(x+h)-f(x))/h\). Para \(f(x)=x^2\), ela é igual a \(2x+h\), portanto carrega um erro de ordem \(h\).

Um passo menor reduz o erro de truncamento, mas pode aumentar o erro de arredondamento.

A diferença avançada precisa apenas de um valor à frente do ponto.

## Diferença central

A diferença central é \((f(x+h)-f(x-h))/(2h)\). Para \(x^2\), ela é exatamente igual a \(2x\), portanto o erro dominante se cancela.

A diferença central é precisa de segunda ordem para funções suaves. Ela precisa de valores em ambos os lados do ponto.

Em uma fronteira do domínio, a diferença central pode não estar disponível.

## Segundas diferenças

A segunda diferença \(f(x+h)-2f(x)+f(x-h)\) aproxima \(h^2f''(x)\). Para \(x^2\), ela é igual a \(2h^2\).

Divida por \(h^2\) para aproximar a segunda derivada. O mesmo padrão de diferenças se estende a derivadas de ordem superior.

Mais pontos geralmente melhoram a ordem, mas também amplificam o erro de arredondamento.
