# Divisão nos inteiros gaussianos

A divisão gaussiana arredonda as partes real e imaginária de um quociente para os números inteiros mais próximos. O resto é menor que o divisor em norma.

## Arredondando o quociente

Divida \(z\) por \(w\) nos números complexos e, em seguida, arredonde ambas as coordenadas para o número inteiro mais próximo para obter o quociente gaussiano.

## A cota do resto

O resto \(r=z-qw\) satisfaz \(N(r)\le N(w)/2\), que é o análogo de um resto menor que o divisor.

## Algoritmo de Euclides

Substituir o par pelo divisor e pelo resto diminui a norma, então o processo termina em um máximo divisor comum.

Para verificar seu entendimento, arredonde um quociente real, eleve o resto ao quadrado e dê um passo do algoritmo de Euclides.

Arredondar o quociente torna os inteiros gaussianos um domínio euclidiano.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com valores menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
