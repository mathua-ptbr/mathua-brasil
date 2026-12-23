# Parâmetros de sobre-relaxação

A sobre-relaxação sucessiva extrapola a correção de Gauss-Seidel por um parâmetro ômega. Um bom ômega pode reduzir substancialmente o número de iterações.

## Parâmetro

A atualização é uma combinação convexa do valor antigo com o valor de Gauss-Seidel quando ômega está entre zero e um. Valores acima de um extrapolam além da correção.

## Valor ótimo

Para matrizes consistentemente ordenadas, o ômega ótimo é dois dividido por um mais a raiz quadrada de um menos o quadrado do raio espectral de Jacobi.

## Intervalo

A convergência exige ômega estritamente entre zero e dois. Fora desse intervalo, a iteração diverge mesmo para sistemas bem condicionados.

Para verificar sua compreensão, forme a combinação, use o raio espectral e limite o ômega.

O SOR é o Gauss-Seidel com uma extrapolação ajustável, e o ajuste é uma otimização unidimensional.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
