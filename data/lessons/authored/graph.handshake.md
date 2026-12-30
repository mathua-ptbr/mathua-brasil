# O lema do aperto de mãos

O lema do aperto de mãos conta cada aresta duas vezes quando os graus são somados. É a primeira restrição que toda sequência de graus deve satisfazer.

## Somando os graus

Para um grafo com \(m\) arestas e graus \(d_1,\dots,d_n\), \(\sum_i d_i = 2m\). Cada aresta contribui com um para o grau de cada extremidade, então o total é par.

## Contando vértices ímpares

O número de vértices de grau ímpar é par, porque a soma dos graus pares é par e o total é par. Uma sequência de graus com um número ímpar de entradas ímpares não pode ser desenhada.

## Grau médio

O grau médio é \(2m/n\). Um grafo com grau médio \(d\) tem, portanto, \(dn/2\) arestas, e um grafo com grau mínimo \(\delta\) tem pelo menos \(\delta n/2\) arestas.

Para verificar seu entendimento, dobre a contagem de arestas, conte os graus ímpares e divida a soma dos graus pela ordem.

Cada aresta é contada nas duas extremidades, e essa única observação restringe toda lista de graus.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
