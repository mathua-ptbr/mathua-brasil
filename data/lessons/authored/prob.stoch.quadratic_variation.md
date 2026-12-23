# Variação quadrática

A variação quadrática de um processo acumula os incrementos ao quadrado. O movimento browniano tem variação quadrática finita, embora suas trajetórias tenham variação total infinita.

## Definição

Para uma partição cuja malha tende a zero, a soma dos incrementos ao quadrado converge em probabilidade para a variação quadrática. Para o movimento browniano em \([0,t]\), esse limite é \(t\).

## Por que isso importa

O cálculo comum supõe que os incrementos ao quadrado desaparecem mais rápido que a primeira potência. As trajetórias brownianas violam isso, de modo que um termo de segunda ordem sobrevive na expansão de Itô.

## Como calculá-la

Para \(B_t\), a variação ao longo de \(n\) subintervalos iguais é uma soma de \(n\) incrementos gaussianos ao quadrado cuja esperança é o comprimento do intervalo.

Para verificar seu entendimento, some os incrementos ao quadrado, compare com a variação total e conte os subintervalos.

A variação quadrática é o termo de correção que torna o cálculo estocástico diferente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
