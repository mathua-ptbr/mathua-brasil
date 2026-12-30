# Quasi-Newton com memória limitada

Um método quasi-Newton armazena uma aproximação da matriz hessiana inversa, que é uma matriz completa. A memória limitada mantém apenas os últimos pares de atualização e os aplica por meio de uma recursão de dois laços.

## O armazenamento

Cada iteração armazena o passo e a variação do gradiente, dois vetores da dimensão do problema. Com uma memória de dez pares, o custo é de vinte vetores, independentemente da dimensão.

## A recursão de dois laços

O produto da matriz inversa aproximada por um vetor é calculado percorrendo os pares de trás para frente e depois de frente para trás. O resultado é igual ao produto da matriz densa implícita sem construí-la.

## O escalonamento

Um escalonamento escalar da matriz inicial é escolhido a partir do par mais recente, de modo que o passo implícito tenha um comprimento razoável. Essa escolha é o que torna o método competitivo com um método do gradiente bem ajustado em problemas mal escalonados.

Para verificar seu entendimento, mantenha os pares de passos recentes, percorra os pares de trás para frente e use o par mais recente.

O quasi-Newton com memória limitada mantém a informação de curvatura que cabe em um orçamento fixo e descarta o restante.
