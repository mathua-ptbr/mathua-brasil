# A Função de Distribuição

**Função de distribuição:** $F(x) = P(X \le x)$. Ela é não decrescente e contínua à direita, com limite zero em menos infinito e limite um em mais infinito.

## Acumulando probabilidade

A função de distribuição reúne toda a probabilidade até o ponto $x$. A monotonicidade decorre do fato de que os eventos $\{X \le x\}$ crescem à medida que $x$ aumenta. A continuidade à direita é uma convenção que combina com o uso de uma desigualdade fechada, e os dois limites nos extremos registram que a variável é finita com probabilidade um. Juntas, essas propriedades caracterizam completamente as funções de distribuição.

## Resolvido: um intervalo

A probabilidade de que $X$ caia no intervalo $(a, b]$ é $F(b) - F(a)$, porque subtrair a probabilidade acumulada abaixo de $a$ deixa a probabilidade do intervalo que termina em $b$. Se a função de distribuição salta em um ponto, o tamanho do salto é a probabilidade de que $X$ seja exatamente igual a esse ponto. Variáveis aleatórias contínuas não têm saltos, então cada ponto individual tem probabilidade zero.

## Saltos e densidades

Uma função de distribuição é uma função escada exatamente quando a variável aleatória é discreta. Ela é uma integral de uma densidade, e portanto contínua, quando a variável aleatória é contínua. A função de distribuição geral pode fazer as duas coisas: uma escada com uma parte suave entre os degraus. É por isso que um único objeto, a função de distribuição, descreve toda variável aleatória sem precisar separar em casos.
