# A fórmula do cadarço

A fórmula do cadarço calcula a área de um polígono a partir das coordenadas de seus vértices, somando produtos cruzados ao longo do contorno.

## A fórmula

Some \(x_i y_{i+1}-x_{i+1} y_i\) ao longo dos vértices e, em seguida, divida por dois o valor absoluto.

## Orientação

Inverter a ordem dos vértices muda o sinal da soma, mas não a área, de modo que o valor absoluto elimina a orientação.

## Triângulos

Para um triângulo, a soma do cadarço é o dobro da área, o que coincide com a fórmula do determinante.

Para verificar seu entendimento, liste os vértices em ordem, inverta a ordem e tome três vértices.

A fórmula funciona para qualquer polígono simples cujos vértices estejam listados em ordem.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
