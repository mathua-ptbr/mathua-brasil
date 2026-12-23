# A equação de Fokker-Planck

A equação de Fokker-Planck descreve como a densidade de uma difusão evolui no tempo. É a equação direta (forward) dual ao gerador reverso (backward).

## A equação

A densidade satisfaz \(\partial_t p=-\partial_x(b p)+\tfrac12\partial_{xx}(\sigma^2 p)\), com deriva (drift) \(b\) e difusão \(\sigma\).

## Interpretação

O primeiro termo transporta a probabilidade com a deriva e o segundo a espalha com a difusão.

## Caso estacionário

Igualar a derivada temporal a zero fornece a densidade invariante, que, para coeficientes constantes, é gaussiana.

Para verificar sua compreensão, escreva o termo de deriva, leia transporte e elimine a derivada temporal.

A equação direta (forward) move densidades, não trajetórias.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
