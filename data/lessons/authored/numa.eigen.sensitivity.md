# Sensibilidade dos autovalores

Um autovalor se desloca quando a matriz é perturbada, e esse deslocamento depende do ângulo entre seus autovetores à esquerda e à direita. Autovalores quase defectivos são muito mais sensíveis do que sugere o número de condição da matriz.

## Deslocamento de primeira ordem

Para um autovalor simples, \(d\lambda=v^{T}Eu/(v^{T}u)\), em que \(u\) e \(v\) são os autovetores à direita e à esquerda. O denominador pode ser minúsculo mesmo quando \(A\) é bem condicionada.

## O fator de amplificação

A quantidade \(1/|v^{T}u|\) é o número de condição do autovalor. Ele é igual a um para uma matriz normal e cresce sem limite à medida que o autovalor se torna defectivo.

## Leitura prática

Um aglomerado de autovalores é difícil de resolver individualmente porque as perturbações misturam o aglomerado. Por isso, os algoritmos calculam subespaços invariantes em vez de vetores isolados.

Para verificar sua compreensão, perturbe a matriz, forme a sobreposição recíproca e resolva um aglomerado.

Um autovalor é tão estável quanto o ângulo entre seus dois autovetores.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
