# A condição da secante

A condição da secante exige que o modelo atualizado reproduza a variação observada ao longo do último passo. É uma equação para uma matriz inteira, então muitas atualizações a satisfazem.

## Enunciado

\(B_{k+1}s_k=y_k\), com \(s_k=x_{k+1}-x_k\) e \(y_k=F(x_{k+1})-F(x_k)\). Em uma dimensão, ela determina o coeficiente angular exatamente.

## Subdeterminada em dimensões maiores

A condição fixa uma direção de uma matriz \(n\times n\). Um princípio de variação mínima seleciona a atualização de posto um entre todas as soluções.

## Papel na convergência

Satisfazer a condição a cada passo é o que produz convergência superlinear. Sem ela, a iteração pode estagnar.

Para verificar seu entendimento, escreva o passo e a variação, conte equações e incógnitas e imponha a condição.

Uma única equação escalar deixa a maior parte do jacobiano aproximado livre.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
