# Elementos finitos

O método dos elementos finitos aproxima a solução por polinômios definidos por partes sobre uma malha. Ele impõe a forma fraca elemento por elemento, o que se adapta a geometrias irregulares.

## Forma fraca

Multiplicar por uma função de teste e integrar por partes reduz a ordem das derivadas. As condições de contorno entram na integral em vez de no espaço de aproximação.

## Funções de base

Cada nó carrega uma função chapéu que vale um nesse nó e zero nos nós vizinhos. Em uma dimensão, n elementos dão n+1 nós.

## Montagem

As matrizes dos elementos são somadas à matriz global nos nós compartilhados. A matriz global é esparsa porque cada função de base se sobrepõe apenas aos seus vizinhos.

Para verificar seu entendimento, multiplique por uma função de teste, desenhe uma função chapéu e monte as matrizes dos elementos.

A forma fraca transfere a derivação para as funções de teste e deixa um sistema esparso.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
