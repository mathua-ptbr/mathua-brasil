# Aceleração de Aitken

A aceleração de Aitken estima o limite de uma sequência de convergência lenta a partir de três termos consecutivos. Ela remove o erro geométrico dominante.

## A correção do delta ao quadrado

Para três iterados, a correção usa \(\Delta x_n=x_{n+1}-x_n\) e \(\Delta^2x_n=x_{n+2}-2x_{n+1}+x_n\).

A estimativa acelerada é \(x_n-(\Delta x_n)^2/\Delta^2x_n\). Ela extrapola a cauda geométrica até o seu limite.

O denominador pode ser pequeno, então calcule as diferenças antes de dividir.

## Por que funciona para erro geométrico

Se o erro diminui por um fator constante a cada passo, os iterados têm a forma \(L+Cr^n\). A aceleração de Aitken recupera \(L\) exatamente.

Uma razão próxima de 1 indica convergência lenta. A correção pode então remover a maior parte do erro restante em um único passo.

Uma razão próxima de 0 indica que a sequência já é rápida, então a aceleração ajuda menos.

## Quando ela ajuda

A aceleração de Aitken é útil para iteração de ponto fixo com convergência linear. Ela pode ser aplicada repetidamente à sequência acelerada.

Ela pode amplificar ruído quando as diferenças são muito pequenas ou quando o erro não é geométrico. Verifique a sequência antes de confiar na estimativa.

Se a aceleração produzir um valor muito fora do intervalo dos iterados, suspeite de um denominador próximo de zero.
