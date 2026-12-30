# Métodos de pontos interiores primal-dual

Os métodos primal-duais tratam o ponto primal, as folgas e os multiplicadores como incógnitas e conduzem os produtos de complementaridade ao parâmetro em conjunto.

## Os resíduos

Três resíduos medem estacionariedade, viabilidade e complementaridade. Um passo deve reduzir os três, e o resíduo de complementaridade é aquele que o parâmetro controla diretamente.

## O sistema de Newton

Linearizar os resíduos fornece um sistema cuja matriz é a matriz KKT com um bloco diagonal de complementaridade. O bloco muda a cada iteração, de modo que a fatoração é reconstruída a cada vez.

## O comprimento do passo

Uma regra de fração até a fronteira mantém as folgas e os multiplicadores positivos. O mesmo comprimento se aplica a ambos, e é por isso que o iterado permanece dentro do cone.

Para verificar sua compreensão, calcule o resíduo de complementaridade, conte as incógnitas e respeite a positividade.

Um método primal-dual é o método de Newton sobre um sistema KKT perturbado, com a perturbação conduzida a zero.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
