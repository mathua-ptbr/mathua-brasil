# Produtos matriz-vetor esparsos

Um produto matriz-vetor esparso toca cada elemento não nulo uma vez e escreve uma entrada de saída por linha. Seu custo é proporcional ao número de elementos não nulos, e não ao quadrado da ordem.

## Contagem de operações

Cada elemento não nulo contribui com uma multiplicação e uma adição, de modo que o produto custa nnz operações de multiplicação e adição. A saída tem uma entrada por linha.

## Tráfego de memória

O produto é limitado pela memória: a leitura dos valores, dos índices de coluna e do vetor de entrada domina a aritmética. O bloqueio de linhas melhora o reúso da entrada.

## Paralelismo

As linhas são independentes, então o produto se paraleliza sem sincronização. O balanceamento de carga sofre quando os comprimentos das linhas variam muito.

Para verificar seu entendimento, conte as multiplicações e adições, identifique os fluxos e divida por linhas.

O produto esparso é um problema de memória mais do que um problema aritmético.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
