# O quociente de Rayleigh

O quociente de Rayleigh é uma média ponderada dos autovalores, com pesos provenientes das componentes do vetor. Ele é estacionário exatamente nos autovetores.

## Definição

Para uma matriz simétrica, \(R(x)=x^{T}Ax/x^{T}x\) está entre o menor e o maior autovalor. Escalar \(x\) deixa o quociente inalterado.

## Estacionariedade

Um gradiente nulo significa \(Ax=R(x)x\), logo todo ponto estacionário é um autovetor. O quociente nesse ponto é igual ao autovalor correspondente.

## Taxa de convergência

A iteração das potências converge a uma taxa determinada pela razão entre os dois maiores autovalores em módulo. O quociente converge duas vezes mais rápido que o vetor.

Para verificar sua compreensão, calcule o quociente, iguale o gradiente a zero e compare a razão entre os autovalores.

O quociente transforma um vetor no autovalor que ele representa mais proximamente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
