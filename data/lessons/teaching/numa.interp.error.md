# O Erro de Interpolação

**Erro de interpolação:** a diferença entre uma função e seu polinômio interpolador, proporcional ao produto das distâncias aos nós e à derivada seguinte da função.

## A fórmula do erro

O erro em um ponto é o produto das distâncias desse ponto a cada nó, vezes o valor da derivada de ordem (n+1) em algum ponto desconhecido dentro do intervalo, dividido por um fatorial. O produto dos nós se anula nos nós, de modo que o interpolador coincide exatamente com a função nesses pontos, e cresce entre os nós, onde o erro reside.

## Resolvido: o produto dos nós

Com nós igualmente espaçados em zero, um e dois, o produto dos nós em um ponto entre um e dois é pequeno, porque o ponto está próximo de dois nós. Perto do ponto médio de um intervalo o produto é máximo. Essa é a forma da curva de erro e a razão pela qual mais nós nem sempre ajudam nas extremidades.

## O fenômeno de Runge

Adicionar nós igualmente espaçados pode fazer o interpolador oscilar violentamente perto das extremidades do intervalo, mesmo quando a função é suave. As derivadas de ordem superior crescem mais rápido do que o produto dos nós diminui, de modo que o erro máximo diverge. Escolher os nós de outra forma, ou abandonar o polinômio único em favor de splines, é o remédio.
