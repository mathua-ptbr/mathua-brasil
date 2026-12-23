# Resíduos de métodos iterativos

O resíduo de uma solução aproximada mede o quão longe o sistema está de ser satisfeito. Ele é calculável sem que se conheça o erro.

## Definição

Para uma solução aproximada x, o resíduo é b menos Ax. Sua norma limita o erro por meio do número de condição de A.

## Recursão

Os métodos iterativos frequentemente atualizam o resíduo de forma recursiva. Isso evita um novo produto matriz-vetor a cada passo, mas acumula erro de arredondamento.

## Critério de parada

Um resíduo relativo abaixo de uma tolerância é a regra de parada usual. A tolerância deve ser lida em relação à escala de b e de A.

Para verificar seu entendimento, calcule b menos Ax, atualize o resíduo e defina uma tolerância.

O resíduo é a única medida de erro que um método iterativo consegue ver diretamente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, e não uma aproximação.
