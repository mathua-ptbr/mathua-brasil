# O método do tiro

O método do tiro transforma um problema de contorno em um problema de valor inicial com uma inclinação inicial desconhecida.

## Escolha uma inclinação inicial

Substitua a derivada inicial ausente por um parâmetro m. Resolva o problema de valor inicial a partir da fronteira esquerda. O valor calculado na fronteira direita é uma função de m.

## Integre até a fronteira

A integração usa qualquer solucionador de EDO preciso. O resíduo é o valor calculado à direita menos o valor prescrito à direita. Um resíduo nulo significa que a inclinação escolhida está correta.

## Atualize a inclinação

Use um passo de busca de raízes, como o método da secante, para atualizar m. Repita até que o resíduo seja pequeno. A trajetória final satisfaz ambas as condições de contorno.

Uma resposta completa enuncia a relação que governa o problema, substitui os valores dados e lê o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma única cadeia, e a sequência de exercícios pede uma família de cada seção, para que o estudante mantenha conectados a definição, o cálculo e a interpretação.
