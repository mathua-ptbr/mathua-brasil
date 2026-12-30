# Lagrangiano aumentado

O lagrangiano aumentado adiciona um termo de multiplicador à penalidade quadrática. O multiplicador carrega a informação de primeira ordem que a penalidade sozinha não possui, de modo que o método pode convergir sem levar o peso ao infinito. Cada iteração externa atualiza o multiplicador e o peso da penalidade, e cada iteração interna minimiza o objetivo aumentado.

## Atualizando um multiplicador

Após minimizar o objetivo aumentado para o multiplicador atual, atualize-o somando o peso vezes o valor da restrição. Uma restrição viável o deixa inalterado. A atualização é um passo de subida dual, e é o que impulsiona o multiplicador em direção ao seu valor ótimo.

## Calculando o valor do objetivo aumentado

Tome o objetivo original, some o multiplicador vezes o valor da restrição e some metade do peso vezes o quadrado do valor da restrição. Em um ponto viável, os dois últimos termos se reduzem ao multiplicador vezes zero. O valor é usado apenas por meio da minimização, então uma constante aditiva não importa.

## Testando um passo de convergência

Declara-se a convergência quando a violação da restrição está abaixo de uma tolerância e a variação entre os multiplicadores está abaixo de outra. Ambas são necessárias, pois uma violação pequena com um multiplicador ainda em movimento significa que o dual não se estabilizou. O peso é aumentado apenas quando a violação não cai rápido o suficiente.

O lagrangiano aumentado corrige o problema de precisão de uma penalidade pura, mantendo a resolução interna sem restrições. É o método padrão por trás de muitos solvers com restrições.
