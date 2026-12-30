# Métodos de região de confiança

Um método de região de confiança minimiza um modelo local dentro de uma bola cujo raio ele controla. O raio cresce quando o modelo prevê bem e diminui quando não prevê.

## A razão

A razão de concordância é a redução real dividida pela redução prevista. Uma razão acima de 0,75 sugere um raio maior; abaixo de 0,25 sugere um raio menor.

## O subproblema

Minimizar uma quadrática dentro de uma bola é um problema com restrição resolvido por uma iteração dogleg ou de gradiente conjugado. A solução fica na fronteira quando o modelo é ilimitado inferiormente.

## Robustez

Como cada passo é limitado, a convergência pode ser provada a partir de pontos de partida distantes. Uma busca linear precisa de mais cuidado para alcançar a mesma garantia.

Para verificar seu entendimento, calcule a redução real, resolva dentro da bola e limite cada passo.

O raio de confiança é uma afirmação medida sobre até onde o modelo pode ser considerado confiável.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
